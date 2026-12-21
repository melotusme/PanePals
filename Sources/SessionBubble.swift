import Cocoa
import SwiftUI

final class SessionPanel: NSPanel {
  override var canBecomeKey: Bool { controller.sessions.expanded }
  override func cancelOperation(_ sender: Any?) { controller.sessions.collapse() }
}

final class SessionHost: NSHostingView<SessionBubble> {
  override func acceptsFirstMouse(for event: NSEvent?) -> Bool { true }
}

extension Conversation {
  var threadURL: URL? {
    let key = String(id.dropFirst(source.count + 1))
    guard source == "Codex", UUID(uuidString: key) != nil else { return nil }
    return URL(string: "codex://threads/" + key)
  }
  var symbol: String {
    switch state {
    case "working": return "circle.dotted"
    case "blocked": return "hand.raised.fill"
    case "done": return "checkmark.circle.fill"
    case "error": return "exclamationmark.circle.fill"
    case "stopped": return "stop.circle"
    default: return "bubble.left"
    }
  }
}

private typealias HoverState<T> = SwiftUI.State<T>
struct SessionBubble: View {
  @ObservedObject var center: SessionCenter
  @HoverState private var hovered: String?
  @Environment(\.accessibilityReduceMotion) private var reduced

  var body: some View {
    Group {
      if center.expanded {
        SessionList(center: center)
      } else {
        VStack(spacing: 0) {
          ForEach(center.preview) { row in
            compact(row)
          }
          HStack(spacing: 8) {
            Button {
              center.show(nil)
            } label: {
              HStack(spacing: 5) {
                Image(systemName: "text.bubble")
                Text("全部会话 · " + String(center.book.rows.count))
                Image(systemName: "chevron.right").font(.system(size: 9, weight: .semibold))
              }.frame(height: 26).contentShape(Rectangle())
            }
            Spacer()
            if center.removed != nil {
              Button("撤销移除") { center.undo() }.foregroundStyle(Color.accentColor)
            }
            Button {
              center.toggleBubble(nil)
            } label: {
              Image(systemName: "minus").frame(width: 26, height: 24).contentShape(Rectangle())
            }.help("隐藏气泡，按住 Option 单击桌宠可恢复").accessibilityLabel("隐藏会话气泡")
          }.font(.system(size: 11, weight: .medium)).foregroundStyle(.secondary)
            .padding(.leading, 9).padding(.trailing, 2).frame(height: 26)
        }.padding(4).buttonStyle(.plain)
      }
    }
    .frame(maxWidth: .infinity, maxHeight: .infinity)
    .background(.regularMaterial, in: RoundedRectangle(cornerRadius: 16, style: .continuous))
    .overlay(
      RoundedRectangle(cornerRadius: 16, style: .continuous).strokeBorder(
        .primary.opacity(0.12), lineWidth: 1
      ).allowsHitTesting(false)
    )
    .onExitCommand { center.collapse() }
  }

  private func compact(_ row: Conversation) -> some View {
    let over = hovered == row.id
    return HStack(spacing: 3) {
      Button {
        center.show(nil, force: true, row: row)
      } label: {
        HStack(spacing: 8) {
          Image(systemName: row.symbol).font(.system(size: 14, weight: .semibold))
            .foregroundStyle(row.color).frame(width: 17)
          Text(row.label).font(.system(size: 13, weight: .medium)).lineLimit(1).truncationMode(
            .tail)
          Spacer(minLength: 1)
          Text(over ? row.agent : row.status).font(.system(size: 11, weight: .medium))
            .lineLimit(1).frame(maxWidth: over ? 80 : 50, alignment: .trailing).foregroundStyle(
              .secondary)
        }.frame(height: 36).contentShape(Rectangle())
      }.accessibilityLabel(row.label + "，" + row.agent + "，" + row.status)
      if over {
        Button {
          center.remove(row.id)
        } label: {
          Image(systemName: "xmark").font(.system(size: 10, weight: .semibold))
            .foregroundStyle(.secondary).frame(width: 24, height: 28).contentShape(Rectangle())
        }.help("仅从列表移除").accessibilityLabel("移除 " + row.label)
      } else {
        Color.clear.frame(width: 7, height: 28)
      }
    }.padding(.leading, 9).padding(.trailing, 2).frame(height: 38)
      .accessibilityAction(named: "移除") { center.remove(row.id) }
      .background(Color.primary.opacity(over ? 0.09 : 0), in: RoundedRectangle(cornerRadius: 11))
      .contentShape(Rectangle())
      .onHover { inside in
        withAnimation(reduced ? nil : .easeOut(duration: 0.12)) {
          if inside { hovered = row.id } else if hovered == row.id { hovered = nil }
        }
      }
  }
}
