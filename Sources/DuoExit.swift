import Cocoa

struct DuoExit {
  enum Mode: Int, CaseIterable {
    case random, off, fixed
    var title: String {
      switch self {
      case .random: return "随机"
      case .off: return "关闭"
      case .fixed: return "指定组合"
      }
    }
  }

  enum Action: Int, CaseIterable {
    case cloud = 15
    case scooter, garden
    var title: String {
      switch self {
      case .cloud: return "踩云"
      case .scooter: return "骑滑板车"
      case .garden: return "钻花丛"
      }
    }
  }

  let defaults: UserDefaults
  var mode: Mode {
    get { Mode(rawValue: defaults.integer(forKey: "duoExitMode")) ?? .random }
    nonmutating set { defaults.set(newValue.rawValue, forKey: "duoExitMode") }
  }
  func action(_ id: String) -> Action {
    Action(rawValue: defaults.integer(forKey: "duoExit." + id)) ?? .cloud
  }
  func set(_ action: Action, for id: String) {
    defaults.set(action.rawValue, forKey: "duoExit." + id)
    mode = .fixed
  }

  // The pack order changes when the pets trade roles. Read by ID at exit time.
  func next(_ ids: [String], deck: inout Deck) -> (Int, Int)? {
    if ids.count == 2 {
      switch mode {
      case .off: return nil
      case .fixed: return (action(ids[0]).rawValue, action(ids[1]).rawValue)
      case .random: break
      }
    }
    let kind = deck.draw(Action.cloud.rawValue..<(Action.garden.rawValue + 1))
    return (kind, kind)
  }

  func addMenu(
    _ menu: NSMenu, team: [(id: String, name: String)], preview: (() -> Void)? = nil
  ) {
    guard team.count == 2 else { return }
    let exits = menu.group("双人离场 · " + mode.title)
    for option in Mode.allCases {
      exits.addItem(Item(option.title, mode == option) { self.mode = option })
    }
    exits.addItem(.separator())
    for pet in team {
      let selected = action(pet.id)
      let choices = exits.group(pet.name + " · " + selected.title)
      for option in Action.allCases {
        choices.addItem(Item(option.title, selected == option) { self.set(option, for: pet.id) })
      }
    }
    if let preview { exits.addItem(Item("预览指定组合", false, preview)) }
  }
}
