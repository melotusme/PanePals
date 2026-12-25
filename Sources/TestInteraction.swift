import Cocoa

func verifyInteraction() {
  let suite = "PanePals.Interaction." + UUID().uuidString.replacingOccurrences(of: "-", with: "")
  let defaults = UserDefaults(suiteName: suite)!
  defer { defaults.removePersistentDomain(forName: suite) }
  let settings = Interaction(defaults: defaults)
  let ids = Interaction.activities.map(\.id)
  precondition(Set(ids).count == ids.count && Set(ids).isSuperset(of: 0..<37))
  precondition(Interaction.family(118) == 18 && Interaction.family(206) == 206)
  precondition(!settings.start(6, pinned: false, now: 0).loop)
  precondition(settings.start(6, pinned: true, now: 0).loop)
  settings.mode = 1
  precondition(!settings.start(6, pinned: true, now: 0).loop)
  settings.mode = 2
  precondition(settings.start(6, pinned: false, now: 0).loop)
  settings.limit = 60
  settings.spacing = 0
  settings.toggle(.improve, 6)
  settings.toggle(.hidden, 6)
  settings.toggle(.hidden, Interaction.daily)
  let saved = Interaction(defaults: UserDefaults(suiteName: suite)!)
  precondition(saved.spacing == 0 && saved.mode == 2 && saved.limit == 60)
  let timed = saved.start(18, pinned: false, now: 5)
  precondition(!timed.done(64.99) && timed.done(65))
  precondition(saved.dailyChoice([0]) == nil && saved.dailyChoice([0, 1]) == 1)
  settings.mode = 3
  var run = settings.start(118, pinned: true, now: 0)
  precondition(!run.loop && run.remaining.count == Interaction.games.count)
  precondition(!run.remaining.contains(6) && !run.remaining.contains(18))
  settings.toggle(.hidden, 0)
  var seen = Set<Int>()
  while let k = run.next(1, hidden: settings.marked(.hidden)) {
    precondition(k != 0 && seen.insert(k).inserted)
  }
  precondition(seen.count == Interaction.games.count - 1)
  settings.toggle(.hidden, 6)
  precondition(saved.marked(.improve).contains(6) && !saved.marked(.hidden).contains(6))
  var deck = Deck()
  _ = deck.draw(0..<5)
  precondition(deck.pick(0..<5, allowing: { $0 == 3 }) == 3)
  precondition(deck.pick(0..<5, allowing: { _ in false }) == nil)
  for exit in DuoExit.Action.allCases { settings.toggle(.hidden, exit.rawValue) }
  var exits = Deck()
  precondition(DuoExit(defaults: defaults).next(["a", "b"], deck: &exits) == nil)

  let work = CGRect(x: -1600, y: 20, width: 1600, height: 900)
  let frame = CGRect(x: -950, y: 40, width: 300, height: 200)
  for n in [0, 40, 100] {
    let box = Interaction.court(frame, in: work, spacing: n)
    precondition(box.midX == frame.midX && box.height == 200 && work.contains(box))
    precondition(box.width == 300 + CGFloat(n) * 9)
  }
  precondition(Interaction.drag(frame, in: work, start: 40, dx: 90) == 60)
  precondition(Interaction.drag(frame, in: work, start: 40, dx: -900) == 0)
  precondition(
    work.contains(Interaction.court(frame.offsetBy(dx: 600, dy: 0), in: work, spacing: 100)))
}
