import Cocoa

// A style is a set of local replacements, never an additional pet.
// Keep the original pack IDs as the preference and session keys.
enum ArtStyle: String, CaseIterable {
  case original, clay, felt, cardboard, crochet, fabric

  var title: String {
    switch self {
    case .original: return "暖彩绘本"
    case .clay: return "黏土定格"
    case .felt: return "羊毛毡"
    case .cardboard: return "纸板箱"
    case .crochet: return "钩织玩偶"
    case .fabric: return "布偶拼布"
    }
  }

  static let root = packsRoot.deletingLastPathComponent().appendingPathComponent("Styles")
  static let preference = "artStyle"

  private func folder(_ root: URL) -> URL? {
    let sub = root.appendingPathComponent(rawValue)
    guard self != .original,
      [root, sub].allSatisfy({
        (try? fm.attributesOfItem(atPath: $0.path)[.type] as? FileAttributeType) == .typeDirectory
      })
    else { return nil }
    return sub
  }

  func available(_ team: [Pack], root: URL = root) -> Bool {
    if self == .original { return true }
    guard let folder = folder(root) else { return false }
    return team.contains { pack in
      let dir = folder.appendingPathComponent(pack.id)
      return (try? fm.attributesOfItem(atPath: dir.path)[.type] as? FileAttributeType) == .typeDirectory
        && Pack.file(dir, "pet.json", limit: 65536) != nil
    }
  }

  // Build the entire cast before replacing any running actor. Unrelated
  // characters without an override retain their own original artwork.
  func cast(_ base: [Pack], root: URL = root) -> [Pack]? {
    if self == .original { return base }
    guard let folder = folder(root) else { return nil }
    var result = base
    var changed = false
    for (index, pack) in base.enumerated() {
      let dir = folder.appendingPathComponent(pack.id)
      if !fm.fileExists(atPath: dir.path) { continue }
      guard let replacement = Pack.load(dir), replacement.id == pack.id else { return nil }
      result[index] = replacement
      changed = true
    }
    return changed ? result : nil
  }
}

extension Controller {
  func addStyles(_ menu: NSMenu) {
    let options = menu.group("切换画风 · " + artStyle.title)
    for choice in ArtStyle.allCases where choice.available(packs) {
      let item = Item(choice.title, choice == artStyle) {
        guard choice != self.artStyle else { return }
        guard self.reloadPacks(style: choice) else {
          alert("暂时无法切换画风", "请检查对应目录的 pet.json 和 24 张基础图。已保留当前画风。")
          return
        }
        prefs.set(choice.rawValue, forKey: ArtStyle.preference)
      }
      options.addItem(item)
    }
    options.addItem(.separator())
    options.addItem(Item("打开画风目录…") {
      do {
        try fm.createDirectory(at: ArtStyle.root, withIntermediateDirectories: true,
          attributes: [.posixPermissions: 0o700])
        NSWorkspace.shared.open(ArtStyle.root)
      } catch { alert("无法打开画风目录", error.localizedDescription) }
    })
  }
}

func verifyStyles(_ tmp: URL) throws {
  let base = Pack.all(in: tmp)
  let root = tmp.appendingPathComponent("Styles")
  precondition(ArtStyle.original.cast(base, root: root)?.count == base.count)
  for choice in ArtStyle.allCases.dropFirst() {
    precondition(!choice.available(base, root: root))
    let dir = root.appendingPathComponent(choice.rawValue)
    try fm.createDirectory(at: dir, withIntermediateDirectories: true)
    let dest = dir.appendingPathComponent("alpha")
    try fm.copyItem(at: tmp.appendingPathComponent("alpha"), to: dest)
    precondition(choice.available(base, root: root))
    let team = choice.cast(base, root: root)!
    precondition(team.map { $0.id } == base.map { $0.id })
    precondition(team[0].dir?.path == dest.path && team[1].dir == base[1].dir)
    try fm.removeItem(at: dest.appendingPathComponent("23.png"))
    precondition(choice.cast(base, root: root) == nil)
    try fm.removeItem(at: dest)
    try fm.createSymbolicLink(at: dest, withDestinationURL: tmp.appendingPathComponent("alpha"))
    precondition(choice.cast(base, root: root) == nil)
  }
}
