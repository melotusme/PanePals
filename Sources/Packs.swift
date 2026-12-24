import Cocoa
import ImageIO

let packsRoot = home.appendingPathComponent("Library/Application Support/PanePals/Packs")
struct Pack {
  struct Metadata: Decodable { let id, displayName: String }
  let id, name: String
  let dir: URL?
  let frames: [NSImage]
  let jump: JumpPoses
  let taps: TapLibrary
  let touches: TouchLibrary
  var companion: Bool {
    guard let dir else { return false }
    return Self.file(dir, "spritesheet.webp", limit: 16 << 20) != nil
  }
  static func file(_ dir: URL, _ name: String, limit: Int) -> URL? {
    let url = dir.appendingPathComponent(name)
    guard let attrs = try? fm.attributesOfItem(atPath: url.path),
      attrs[.type] as? FileAttributeType == .typeRegular, let size = attrs[.size] as? Int, size > 0,
      size <= limit
    else { return nil }
    return url
  }
  static func load(_ dir: URL) -> Pack? {
    guard
      (try? fm.attributesOfItem(atPath: dir.path)[.type] as? FileAttributeType) == .typeDirectory,
      let meta = file(dir, "pet.json", limit: 65536), let data = try? Data(contentsOf: meta),
      let info = try? JSONDecoder().decode(Metadata.self, from: data),
      info.id == dir.lastPathComponent,
      info.id.wholeMatch(of: /[a-z0-9][a-z0-9_-]{0,63}/) != nil,
      !info.displayName.isEmpty, info.displayName.count <= 40,
      info.displayName.rangeOfCharacter(from: .controlCharacters) == nil
    else { return nil }
    var frames = [NSImage]()
    for n in 0..<24 {
      guard let url = file(dir, "\(n).png", limit: 4 << 20),
        let src = CGImageSourceCreateWithURL(url as CFURL, nil),
        CGImageSourceGetType(src) as String? == "public.png",
        let props = CGImageSourceCopyPropertiesAtIndex(src, 0, nil) as? [String: Any],
        let w = props[kCGImagePropertyPixelWidth as String] as? Int,
        let h = props[kCGImagePropertyPixelHeight as String] as? Int,
        (1...1024).contains(w), (1...1024).contains(h),
        let cg = CGImageSourceCreateImageAtIndex(src, 0, nil)
      else { return nil }
      frames.append(NSImage(cgImage: cg, size: .zero))
    }
    return Pack(
      id: info.id, name: info.displayName, dir: dir, frames: frames, jump: JumpPoses(dir: dir),
      taps: TapLibrary(dir), touches: TouchLibrary(dir))
  }
  static func all(in root: URL) -> [Pack] {
    let dirs =
      (try? fm.contentsOfDirectory(
        at: root, includingPropertiesForKeys: nil, options: .skipsHiddenFiles)) ?? []
    return dirs.sorted { $0.lastPathComponent < $1.lastPathComponent }.compactMap(load)

  }
  static func copy(_ pack: Pack, to dest: URL, includeFrames: Bool) throws {
    guard let dir = pack.dir else { return }
    var names = ["pet.json"]
    if pack.companion { names.append("spritesheet.webp") }
    if includeFrames {
      names += (0..<24).map { "\($0).png" }
      if pack.jump.frames.count == JumpPoses.count {
        names += (0..<(JumpPoses.count / 8)).map { "hop-\($0).png" }
      }
      names += TapReaction.names.indices.map { "cel-tap-\($0).png" }.filter {
        file(dir, $0, limit: 4 << 20) != nil
      }
      for action in TouchAction.allCases
      where action.files.allSatisfy({
        file(dir, $0, limit: 4 << 20) != nil
      }) {
        names += action.files
      }
      let cels = [
        "swing", "push", "climb", "steps", "stride", "idle", "slide", "ridewalk", "jump", "sand", "castle", "treasure", "kite",
        "kitehelp",
        "tai-a", "tai-b", "tai-c", "tai-d", "baji", "baji-b", "fly", "scoot", "garden",
        "hide", "peek", "outer", "sleep", "hammock", "throw", "windup", "catch",
        "badminton", "overhead", "feather", "football", "greet", "forehead",
      ]
      let props = (try fm.contentsOfDirectory(atPath: dir.path)).filter {
        $0.wholeMatch(of: /cel-prop-[a-z0-9-]{1,40}\.png/) != nil && file(dir, $0, limit: 8 << 20) != nil
      }
      names += props
      names += cels.map { "cel-" + $0 + ".png" }.filter { file(dir, $0, limit: 8 << 20) != nil }
      names += [
        "slide.png", "play.png", "scoot.png", "taiji.png", "baji.png", "taiji-a.png", "taiji-b.png",
      ].filter {
        file(dir, $0, limit: 12 << 20) != nil
      }
    }
    if fm.fileExists(atPath: dest.path) {
      guard
        names.allSatisfy({
          fm.contentsEqual(
            atPath: dir.appendingPathComponent($0).path,
            andPath: dest.appendingPathComponent($0).path)
        })
      else { throw PackError.conflict }
      return
    }
    let parent = dest.deletingLastPathComponent()
    try fm.createDirectory(
      at: parent, withIntermediateDirectories: true, attributes: [.posixPermissions: 0o700])
    let tmp = parent.appendingPathComponent(
      ".import-" + UUID().uuidString.replacingOccurrences(of: "-", with: ""))
    try fm.createDirectory(
      at: tmp, withIntermediateDirectories: false, attributes: [.posixPermissions: 0o700])
    defer { try? fm.removeItem(at: tmp) }
    for name in names {
      guard let url = file(dir, name, limit: 16 << 20) else { throw PackError.invalid }
      try Data(contentsOf: url).write(to: tmp.appendingPathComponent(name))
    }
    try fm.moveItem(at: tmp, to: dest)
  }
}
enum PackError: LocalizedError {
  case invalid, conflict, missing
  var errorDescription: String? {
    switch self {
    case .invalid: return "形象包需要同名目录、pet.json 和 0 至 23 的 PNG 动作帧。"
    case .conflict: return "已有不同内容的同名形象，原文件已保留。"
    case .missing: return "当前形象没有配套的 spritesheet.webp。"
    }
  }
}
func exportPacks(orca: Bool) throws {
  let root = orca ? packsRoot.deletingLastPathComponent().appendingPathComponent("Orca") : petHome()
  let available = packs.filter { $0.companion }
  guard !available.isEmpty else { throw PackError.missing }
  for pack in available {
    try Pack.copy(
      pack, to: root.appendingPathComponent(pack.id + (orca ? ".codex-pet" : "")),
      includeFrames: false)
  }
  if orca { NSWorkspace.shared.open(root) }
}
