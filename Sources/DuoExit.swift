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

  enum Frequency: Int, CaseIterable {
    case occasional, always, never
    var title: String {
      switch self {
      case .occasional: return "偶尔"
      case .always: return "每次"
      case .never: return "关闭"
      }
    }
  }

  struct Schedule {
    private var count = 0
    private var last: Double?
    mutating func allow(_ frequency: Frequency, completed: Bool, now: Double) -> Bool {
      switch frequency {
      case .never: return false
      case .always: break
      case .occasional:
        guard completed else { return false }
        count += 1
        guard count >= 4, last.map({ now - $0 >= 90 }) ?? true else { return false }
      }
      count = 0
      last = now
      return true
    }
  }

  enum Action: Int, CaseIterable {
    case cloud = 15
    case scooter, garden
    case plane = 33
    case bubble, train, hat
    var title: String {
      switch self {
      case .cloud: return "踩云"
      case .scooter: return "骑滑板车"
      case .garden: return "钻花丛"
      case .plane: return "乘纸飞机"
      case .bubble: return "坐泡泡"
      case .train: return "乘星星列车"
      case .hat: return "钻魔术帽"
      }
    }
  }

  let defaults: UserDefaults
  var frequency: Frequency {
    get { Frequency(rawValue: defaults.integer(forKey: "exitFrequency")) ?? .occasional }
    nonmutating set { defaults.set(newValue.rawValue, forKey: "exitFrequency") }
  }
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
    let hidden = Interaction(defaults: defaults).marked(.hidden)
    guard let index = deck.pick(Action.allCases.indices, allowing: {
      !hidden.contains(Action.allCases[$0].rawValue)
    }) else { return nil }
    let kind = Action.allCases[index].rawValue
    return (kind, kind)
  }

  func addMenu(
    _ menu: NSMenu, team: [(id: String, name: String)], preview: (() -> Void)? = nil
  ) {
    let rate = menu.group("退场频率 · " + frequency.title)
    for option in Frequency.allCases {
      let title = option == .occasional ? "偶尔 · 每 4 场，至少间隔 90 秒" : option.title
      rate.addItem(Item(title, frequency == option) { self.frequency = option })
    }
    guard team.count == 2 else { return }
    let exits = menu.group("双人退场 · " + mode.title)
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
