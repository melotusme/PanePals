import Cocoa
import CryptoKit

let releaseURL = URL(string: "https://github.com/melotusme/PanePals/releases/latest/download/")!
let macAsset = "PanePals-macOS.zip"
let publicKey = "O3q9VcGeLhISq6MHf1P6JCcZA1VCFyGPXfO41F8RDUE="
struct Release: Decodable {
  let version: String
  let assets: [String: Artifact]
  struct Artifact: Decodable { let sha256, signature: String }
  func verified(_ data: Data) -> Bool {
    guard let entry = assets[macAsset], let sig = Data(base64Encoded: entry.signature),
      let key = try? Curve25519.Signing.PublicKey(
        rawRepresentation: Data(base64Encoded: publicKey)!),
      version.wholeMatch(of: /[0-9]{1,6}\.[0-9]{1,6}\.[0-9]{1,6}/) != nil
    else { return false }
    let hash = SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined()
    return hash == entry.sha256
      && key.isValidSignature(sig, for: Data("\(macAsset)\n\(version)\n\(hash)".utf8))
  }
}
private enum UpdateError: Error { case rejected }
private func download(_ asset: String, cap: Int) async throws -> Data {
  let config = URLSessionConfiguration.ephemeral
  config.timeoutIntervalForResource = 180
  let session = URLSession(configuration: config)
  defer { session.finishTasksAndInvalidate() }
  let (file, response) = try await session.download(from: releaseURL.appendingPathComponent(asset))
  guard (response as? HTTPURLResponse)?.statusCode == 200, response.url?.scheme == "https",
    let n = try fm.attributesOfItem(atPath: file.path)[.size] as? Int, n > 0, n <= cap
  else { throw UpdateError.rejected }
  return try Data(contentsOf: file)
}
private func check(_ cmd: String, _ args: [String]) throws {
  let p = Process()
  p.executableURL = URL(fileURLWithPath: cmd)
  p.arguments = args
  p.standardOutput = FileHandle.nullDevice
  p.standardError = FileHandle.nullDevice
  try p.run()
  p.waitUntilExit()
  guard p.terminationStatus == 0 else { throw UpdateError.rejected }
}
func unpack(_ zip: Data, _ release: Release, _ tmp: URL) throws -> URL {
  guard release.verified(zip) else { throw UpdateError.rejected }
  let path = tmp.appendingPathComponent(macAsset)
  try zip.write(to: path)
  try check("/usr/bin/ditto", ["-x", "-k", path.path, tmp.path])
  let app = tmp.appendingPathComponent("PanePals.app")
  try check("/usr/bin/codesign", ["--verify", "--strict", "--deep", app.path])
  guard let bundle = Bundle(url: app), bundle.bundleIdentifier == Bundle.main.bundleIdentifier,
    bundle.infoDictionary?["CFBundleShortVersionString"] as? String == release.version
  else { throw UpdateError.rejected }
  try check(app.appendingPathComponent("Contents/MacOS/PanePals").path, ["--verify-default"])
  return app
}
final class Updater: @unchecked Sendable {  // UI state is accessed on the main queue only.
  private var running = false
  private let version = Bundle.main.infoDictionary!["CFBundleShortVersionString"] as! String
  private var enabled: Bool { !prefs.bool(forKey: "disableUpdates") }
  func start() {
    Timer.scheduledTimer(withTimeInterval: 30, repeats: false) { _ in self.run(false) }
    Timer.scheduledTimer(withTimeInterval: 6 * 3600, repeats: true) { _ in self.run(false) }
  }
  func addMenu(_ menu: NSMenu) {
    menu.addItem(Item("后台自动更新", enabled) { prefs.set(self.enabled, forKey: "disableUpdates") })
    menu.addItem(Item("检查更新…  v" + version) { self.run(true) })
  }
  private func run(_ manual: Bool) {
    guard !running, manual || enabled else { return }
    running = true
    let current = version
    Task.detached(priority: .utility) {
      defer { DispatchQueue.main.async { self.running = false } }
      do {
        let data = try await download("update.json", cap: 65536)
        let release = try JSONDecoder().decode(Release.self, from: data)
        guard release.version.compare(current, options: .numeric) == .orderedDescending else {
          if manual { await MainActor.run { alert("已是最新版本", current) } }
          return
        }
        let dest = Bundle.main.bundleURL
        guard dest.lastPathComponent == "PanePals.app" else { throw UpdateError.rejected }
        let zip = try await download(macAsset, cap: 64 << 20)
        let tmp = try fm.url(
          for: .itemReplacementDirectory, in: .userDomainMask, appropriateFor: dest, create: true)
        defer { try? fm.removeItem(at: tmp) }
        let staged = try unpack(zip, release, tmp)
        try await MainActor.run {
          guard manual || self.enabled else { return }
          if controller.alerts.hasAlerts {
            if manual { alert("有未处理的提醒", "处理完提醒后再检查更新。") }
            return
          }
          // Atomic exchange on the same filesystem. Roll back a failed launch.
          guard renamex_np(dest.path, staged.path, UInt32(RENAME_SWAP)) == 0 else {
            throw UpdateError.rejected
          }
          do {
            let p = Process()
            p.executableURL = dest.appendingPathComponent("Contents/MacOS/PanePals")
            try p.run()
            try? fm.removeItem(at: tmp)
            NSApp.terminate(nil)
          } catch {
            renamex_np(dest.path, staged.path, UInt32(RENAME_SWAP))
            throw error
          }
        }
      } catch {
        if manual { await MainActor.run { alert("更新未完成", "请检查网络和应用目录写入权限。未通过校验的更新不会安装。") } }
      }
    }
  }
}
func testUpdates() {
  let entry = Release.Artifact(sha256: "bad", signature: "bad")
  precondition(!Release(version: "3.0.0", assets: [macAsset: entry]).verified(Data()))
}
