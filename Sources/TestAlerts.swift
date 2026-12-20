import Foundation

func testAlerts() {
  var parser = EventDecoder()
  func agent(_ state: String, _ seq: Int) -> [Signal] {
    let json =
      #"{"result":{"type":"agent_list","agents":[{"pane_id":"w1:p3","agent_status":"\#(state)","completion_seq":\#(seq)}]}}"#
    return parser.herdr(Data(json.utf8))
  }
  precondition(agent("done", 3).isEmpty)
  precondition(agent("working", 3).first?.state == "working")
  precondition(agent("blocked", 3).first?.state == "blocked")
  precondition(agent("blocked", 3).isEmpty)
  precondition(agent("idle", 4).first?.state == "done")
  precondition(agent("idle", 4).isEmpty)
  precondition(agent("working", 4).first?.state == "working")
  precondition(agent("done", 5).first?.target == "w1:p3")
  precondition(agent("done", 5).isEmpty)
  parser.clear()
  precondition(agent("done", 6).isEmpty)
  let rex =
    #"{"payload":{"session_id":"session:test","event":{"type":"block_event","payload":{"block_id":"block:abc","name":"program_status_changed","payload":{"record":{"state":"blocked","msg":"private"}}}}}}"#
  let bytes = Data(rex.utf8)
  precondition(parser.rex(bytes)?.state == "blocked")
  precondition(parser.rex(bytes)?.target == "block:abc")
  precondition(
    parser.rex(Data(rex.replacingOccurrences(of: "blocked", with: "done").utf8))?.state == "done")
  precondition(
    parser.rex(Data(rex.replacingOccurrences(of: "block:abc", with: "--help").utf8)) == nil)
  precondition(
    parser.rex(
      Data(rex.replacingOccurrences(of: "program_status_changed", with: "clipboard_written").utf8))
      == nil)
  precondition(
    parser.rex(
      Data(
        rex.replacingOccurrences(of: "program_status_changed", with: "desktop_notification").utf8))?
      .state == "notice")
  precondition(parser.rex(Data("broken".utf8)) == nil)
  precondition(parser.rex(bytes)?.session == "session:test")
  let state: [String: Any] = [
    "session_id": "s", "active_window_id": "w",
    "windows": [["window_id": "w", "focused_block_id": "b"]],
  ]
  precondition(isFocused(state, "s", "w", "b"))
  precondition(!isFocused(state, "s", "another-window", "b"))
  precondition(!isFocused(state, "s", "w", "other"))
  precondition(!isFocused(state, "other", "w", "b"))
  print("Terminal event and focus checks passed")
}
