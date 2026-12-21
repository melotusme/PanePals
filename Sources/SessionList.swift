import SwiftUI

private let statusNames = [
  "working": "进行中", "blocked": "等你确认", "done": "已完成", "error": "出错",
  "stopped": "已中断", "idle": "空闲", "notice": "有提醒", "unknown": "待更新",
]

extension Conversation {
  var agent: String { AlertDisplay.current.name(source) }
  var label: String {
    title.hasPrefix(source + " · ") ? agent + " · " + String(id.suffix(8)) : title
  }
  var status: String { statusNames[state] ?? "待更新" }
  var color: Color {
    switch state {
    case "working": return .blue
    case "blocked", "notice": return .orange
    case "done": return .green
    case "error": return .red
    default: return .secondary
    }
  }
}

struct ListPage<Element> {
  let rows: ArraySlice<Element>
  let current, count, total: Int
  init(_ data: [Element], page: Int, size: Int) {
    total = data.count
    count = max(1, (total + size - 1) / size)
    current = min(max(1, page), count)
    rows = data.dropFirst((current - 1) * size).prefix(size)
  }
}

private typealias LocalState<T> = SwiftUI.State<T>

struct SessionList: View {
  @ObservedObject var center: SessionCenter
  @LocalState private var query = ""
  @LocalState private var agent = ""
  @LocalState private var state = ""
  @LocalState private var page = 1
  @AppStorage("sessions.pageSize") private var size = 20
  @AppStorage("sessions.order") private var order = "最近活动"
  @AppStorage("sessions.ascending") private var ascending = false

  private var results: ListPage<Conversation> {
    let rows = center.book.rows.values.filter { row in
      (agent.isEmpty || agent == row.agent) && (state.isEmpty || state == row.status)
        && (query.isEmpty || (row.label + " " + row.agent).localizedCaseInsensitiveContains(query))
    }.sorted { lhs, rhs in
      func value(_ item: Conversation) -> String {
        switch order {
        case "名称": return item.label
        case "状态": return item.status
        case "来源": return item.agent
        default: return String(item.time)
        }
      }
      let comparison = value(lhs).localizedStandardCompare(value(rhs))
      if comparison == .orderedSame { return lhs.id < rhs.id }
      return ascending ? comparison == .orderedAscending : comparison == .orderedDescending
    }
    return ListPage(rows, page: page, size: size)
  }

  var body: some View {
    let data = results
    VStack(spacing: 10) {
      HStack {
        Button {
          center.collapse()
        } label: {
          Image(systemName: "chevron.left")
        }
        .buttonStyle(.plain).help("收起到桌宠上方")
        Text("全部会话").font(.headline)
        Text(String(center.book.rows.count)).foregroundStyle(.secondary)
        Spacer()
        if center.removed != nil { Button("撤销移除") { center.undo() } }
        Toggle("接收新活动", isOn: Binding(get: { center.tracking }, set: { _ in center.toggle() }))
          .toggleStyle(.switch).controlSize(.small)
      }
      if let row = center.selected {
        HStack {
          VStack(alignment: .leading, spacing: 3) {
            Text(row.label).font(.body.weight(.medium)).lineLimit(3).textSelection(.enabled)
            Text(row.agent + " · " + row.status).font(.caption).foregroundStyle(.secondary)
          }
          Spacer()
          if let link = row.threadURL {
            Button("在 Codex 打开") { NSWorkspace.shared.open(link) }
          }
          Button {
            center.selected = nil
          } label: {
            Image(systemName: "xmark")
          }.buttonStyle(.plain)
        }.padding(9).background(.quaternary, in: RoundedRectangle(cornerRadius: 10))
      }
      HStack {
        TextField("搜索会话或 Agent", text: $query).textFieldStyle(.roundedBorder)
        Picker("来源", selection: $agent) {
          Text("全部来源").tag("")
          ForEach(
            Set(center.book.rows.values.map(\.agent)).union([agent]).subtracting([""]).sorted(),
            id: \.self
          ) { Text($0) }
        }.labelsHidden().frame(width: 116)
        Picker("状态", selection: $state) {
          Text("全部状态").tag("")
          ForEach(statusNames.values.sorted(), id: \.self) { Text($0) }
        }.labelsHidden().frame(width: 96)
      }
      HStack {
        Text(center.tracking ? center.connections.joined(separator: " · ") : "已暂停接收")
          .foregroundStyle(.secondary).lineLimit(1)
        Spacer()
        Picker("排序", selection: $order) {
          ForEach(["最近活动", "名称", "状态", "来源"], id: \.self) { Text($0) }
        }.labelsHidden().frame(width: 104)
        Button {
          ascending.toggle()
        } label: {
          Image(systemName: ascending ? "arrow.up" : "arrow.down")
        }
        .accessibilityLabel(ascending ? "升序" : "降序")
      }.font(.caption)
      Divider()
      if data.total == 0 {
        VStack(spacing: 8) {
          Image(systemName: "bubble.left.and.bubble.right").font(.title).foregroundStyle(.secondary)
          Text(
            center.book.rows.isEmpty
              ? (center.tracking ? "等待新的会话活动" : "打开「接收新活动」开始记录") : "没有符合筛选条件的会话")
          Text("只收录接入后有活动的会话").font(.caption).foregroundStyle(.secondary)
        }.frame(maxWidth: .infinity, maxHeight: .infinity)
      } else {
        ScrollView {
          LazyVStack(spacing: 0) {
            ForEach(data.rows) { row in
              HStack(spacing: 10) {
                VStack(alignment: .leading, spacing: 4) {
                  Text(row.label).font(.body.weight(.medium)).lineLimit(2).textSelection(.enabled)
                  HStack {
                    Text(row.agent)
                    Text(
                      Date(timeIntervalSince1970: Double(row.time) / 1000),
                      format: .dateTime.month().day().hour().minute())
                  }.font(.caption).foregroundStyle(.secondary)
                }
                Spacer()
                Circle().fill(row.color).frame(width: 7, height: 7)
                Text(row.status).font(.callout).frame(width: 58, alignment: .leading)
                Button {
                  center.remove(row.id)
                } label: {
                  Image(systemName: "trash").frame(width: 26, height: 28).contentShape(Rectangle())
                }.buttonStyle(.borderless).help("仅从 PanePals 移除").accessibilityLabel("移除会话")
              }.padding(.vertical, 9).padding(.horizontal, 4).contentShape(Rectangle()).onTapGesture
              { center.selected = center.book.rows[row.id] }
              Divider()
            }
          }
        }.id("\(data.current)-\(query)-\(order)-\(ascending)-\(agent)-\(state)-\(size)")
      }
      HStack {
        Text(
          "第 \(data.total == 0 ? 0 : data.rows.startIndex+1)–\(data.rows.endIndex) 条，共 \(data.total) 条"
        )
        Spacer()
        Picker("每页", selection: $size) {
          ForEach([10, 20, 50, 100], id: \.self) { Text("\($0) 条") }
        }.labelsHidden().frame(width: 76)
        Group {
          Button("«") { page = 1 }.help("首页")
          Button("‹") { page = data.current - 1 }.help("上一页")
        }.disabled(data.current == 1)
        Text("\(data.current) / \(data.count)").monospacedDigit()
        Group {
          Button("›") { page = data.current + 1 }.help("下一页")
          Button("»") { page = data.count }.help("末页")
        }.disabled(data.current == data.count)
      }.controlSize(.small).font(.caption)
      Text(center.warning.isEmpty ? "删除仅移除本地列表项，保留原始对话。新一轮活动会重新显示。" : center.warning)
        .font(.caption).foregroundStyle(.secondary).frame(maxWidth: .infinity, alignment: .leading)
    }.padding(14)
      .onChange(of: [query, agent, state, order, String(size), String(ascending)]) { _ in page = 1 }
  }
}
