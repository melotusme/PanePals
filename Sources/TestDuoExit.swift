import Cocoa

func verifyDuoExit() {
  let suite = "PanePals.test." + UUID().uuidString.replacingOccurrences(of: "-", with: "")
  let defaults = UserDefaults(suiteName: suite)!
  defer { defaults.removePersistentDomain(forName: suite) }
  let settings = DuoExit(defaults: defaults)
  let ids = ["first", "second"]
  var deck = Deck()
  var seen = Set<Int>()
  var cadence = DuoExit.Schedule()
  precondition(settings.frequency == .occasional)
  for i in 1...4 {
    precondition(!cadence.allow(.occasional, completed: false, now: 0))
    precondition(cadence.allow(.occasional, completed: true, now: 0) == (i == 4))
  }
  for _ in 1...8 { precondition(!cadence.allow(.occasional, completed: true, now: 89)) }
  precondition(cadence.allow(.occasional, completed: true, now: 90))
  precondition(!cadence.allow(.never, completed: true, now: 200))
  settings.frequency = .always
  precondition(cadence.allow(settings.frequency, completed: false, now: 201))
  for _ in DuoExit.Action.allCases {
    let (a, b) = settings.next(ids, deck: &deck)!
    precondition(a == b)
    seen.insert(a)
  }
  precondition(seen == [15, 16, 17, 33, 34, 35, 36])
  settings.mode = .off
  precondition(settings.next(ids, deck: &deck) == nil)
  for a in DuoExit.Action.allCases {
    for b in DuoExit.Action.allCases {
      settings.set(a, for: ids[0])
      settings.set(b, for: ids[1])
      let saved = DuoExit(defaults: UserDefaults(suiteName: suite)!)
      precondition(saved.mode == .fixed && saved.frequency == .always)
      precondition(saved.next(ids, deck: &deck)! == (a.rawValue, b.rawValue))
      precondition(saved.next(ids.reversed(), deck: &deck)! == (b.rawValue, a.rawValue))
    }
  }
  precondition(deck.remaining.isEmpty)
  settings.mode = .off
  precondition(settings.next(["first"], deck: &deck) != nil)
  settings.mode = .fixed
  precondition(settings.action("second") == .hat)
  defaults.set(99, forKey: "duoExitMode")
  defaults.set(-1, forKey: "duoExit.first")
  precondition(settings.mode == .random && settings.action("first") == .cloud)
}
