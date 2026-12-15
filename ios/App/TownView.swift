import SpriteKit
import SwiftUI

/// The towns on the road west: those the road has reached open, the rest
/// wait for their tribulation.
struct TownListView: View {
    @Environment(Engine.self) private var engine
    @State private var towns: [TownEntry] = []
    @State private var error: String?

    var body: some View {
        List {
            Section {
                ForEach(towns) { t in
                    if t.reached {
                        NavigationLink { TownView(id: t.id, title: "\(t.name) \(t.english)") } label: { row(t) }
                            .accessibilityIdentifier("town.\(t.id)")
                    } else {
                        row(t).foregroundStyle(.secondary)
                    }
                }
            } footer: {
                Text("A town opens once the road reaches it: its tribulation is the one you are on, or behind you.")
            }
        }
        .overlay {
            if let error { ContentUnavailableView("No towns", systemImage: "building.columns", description: Text(error)) }
        }
        .navigationTitle("城镇 Towns")
        .task {
            do { towns = try await engine.towns() } catch { self.error = error.localizedDescription }
        }
    }

    private func row(_ t: TownEntry) -> some View {
        HStack {
            VStack(alignment: .leading, spacing: 2) {
                Text(t.name).font(Theme.heading(20))
                Text(t.english).font(.subheadline).foregroundStyle(.secondary)
            }
            Spacer()
            if !t.reached {
                Label("第\(t.stage)难", systemImage: "lock").font(.caption).labelStyle(.titleAndIcon)
            }
        }
    }
}

/// A town: its notice board, inn, store, temple, alms, lantern riddle,
/// errand, rumour, gate and stone, each a tap away, as the Mac's town
/// screen has them a key away.
struct TownView: View {
    let id: String
    let title: String
    @Environment(Engine.self) private var engine
    @AppStorage(PinyinSetting.key) private var showPinyin = true
    @State private var town: TownState?
    @State private var note: String?
    @State private var action = TownAction()
    @State private var error: String?
    @State private var scene: TownScene?

    var body: some View {
        Group {
            if let town {
                List {
                    if painting != nil {
                        Color.clear.frame(height: 200).listRowBackground(Color.clear).accessibilityHidden(true)
                    }
                    header(town)
                    if let note {
                        Text(note).font(.callout).foregroundStyle(Theme.ochre)
                            .accessibilityIdentifier("town.note")
                    }
                    TownTrouble(action: action)
                    board(town)
                    services(town)
                    pastimes(town)
                    papers(town)
                }
                .scrollContentBackground(painting == nil ? .automatic : .hidden)
                .background { backdrop }
            } else if let error {
                ContentUnavailableView("The town didn't open", systemImage: "building.columns", description: Text(error))
            } else {
                ProgressView()
            }
        }
        .navigationTitle(title)
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Toggle("Pinyin", isOn: $showPinyin).toggleStyle(.button)
            }
        }
        .onAppear {
            if scene == nil { scene = TownScene(town: id, size: CGSize(width: 390, height: 844)) }
            Task { await load() }
        }
    }

    /// The town's painting (scripts/ios-art.sh), where there is one.
    private var painting: UIImage? { UIImage(named: "town-\(id)") }

    /// The painting behind the town, alive in a TownScene, seen whole
    /// above its header and fading into the page behind the lists below it.
    @ViewBuilder private var backdrop: some View {
        if let scene {
            SpriteView(scene: scene, options: [.allowsTransparency])
                .overlay {
                    LinearGradient(colors: [.clear, Color(.systemGroupedBackground).opacity(0.92)],
                                   startPoint: UnitPoint(x: 0.5, y: 0.22), endPoint: UnitPoint(x: 0.5, y: 0.5))
                }
                .ignoresSafeArea()
                .accessibilityHidden(true)
                .accessibilityIdentifier("town.painting")
        }
    }

    private func load() async {
        do { town = try await engine.town(id) } catch { self.error = error.localizedDescription }
    }

    /// Does a plain service and shows what came of it.
    private func perform(_ what: String) {
        Task {
            await action.run {
                note = nil
                note = try await engine.townDo(id, what)
                town = try await engine.town(id)
            }
        }
    }

    private func header(_ t: TownState) -> some View {
        Section {
            VStack(alignment: .leading, spacing: 8) {
                HStack {
                    Text(t.name).font(Theme.heading(28))
                    Spacer()
                    Button { Speaker.chinese(t.desc) } label: { Image(systemName: "speaker.wave.2") }
                        .buttonStyle(.borderless).accessibilityLabel("Read the town aloud")
                }
                ChineseText(text: t.desc)
                Text(t.descEnglish).font(.callout).foregroundStyle(.secondary)
                HStack(spacing: 16) {
                    Label("\(t.tongqian) 铜钱", systemImage: "circle.circle").accessibilityIdentifier("town.purse")
                    Label("\(t.food) 斋饭", systemImage: "takeoutbag.and.cup.and.straw")
                }
                .font(.footnote.monospacedDigit()).foregroundStyle(Theme.slate)
            }
        }
    }

    private func board(_ t: TownState) -> some View {
        Section("告示栏 Notice board") {
            ForEach(t.quests) { q in
                NavigationLink { QuestScreen(town: id, quest: q.id) } label: {
                    HStack {
                        VStack(alignment: .leading, spacing: 2) {
                            Text(q.title).font(.headline)
                            Text("\(q.giver) · \(q.giverEnglish)").font(.caption).foregroundStyle(.secondary)
                        }
                        Spacer()
                        Text(status(q)).font(.caption).foregroundStyle(q.status == "done" ? Theme.jade : Theme.ochre)
                    }
                }
                .accessibilityIdentifier("quest.\(q.id)")
            }
        }
    }

    private func status(_ q: TownState.Quest) -> String {
        switch q.status {
        case "done": "✓ done"
        case "tomorrow": "tomorrow"
        case "collect": "★ collect"
        case "hunting": "hunting \(q.beaten ?? 0)/\(q.count ?? 0)"
        default:
            switch q.kind {
            case "write": "write · up to +\(q.pay) 铜钱"
            case "hunt": "hunt · +\(q.pay) 铜钱"
            default: "read · +\(q.pay) 铜钱"
            }
        }
    }

    private func services(_ t: TownState) -> some View {
        Section("客栈 · 杂货铺 · 寺庙 Inn, store and temple") {
            service("客栈 Rest at the inn", "Heals you and the party · \(t.prices.inn) 铜钱", "bed.double", id: "town.rest") { perform("rest") }
            NavigationLink { BuyScreen(town: id, sandals: false) } label: {
                Label { line("买斋饭 Buy food", "\(t.prices.foodBundle) 斋饭 for \(t.prices.food) 铜钱, said with the right measure word") } icon: { Image(systemName: "bag") }
            }
            .accessibilityIdentifier("town.buy")
            NavigationLink { BuyScreen(town: id, sandals: true) } label: {
                Label { line("买草鞋 Straw sandals", "\(t.prices.sandals) 铜钱 a pair, for the whole party") } icon: { Image(systemName: "shoeprints.fill") }
            }
            .accessibilityIdentifier("town.sandals")
            service("换 Trade a material", "\(t.prices.barter) 斋饭 for one material from the pack", "arrow.left.arrow.right", id: "town.trade") { perform("trade") }
            NavigationLink { HaggleScreen(town: id) } label: {
                Label { line("讨价还价 Haggle", "Bargain in Chinese for a sack of \(t.prices.haggle) 斋饭") } icon: { Image(systemName: "bubble.left.and.bubble.right") }
            }
            .accessibilityIdentifier("town.haggle")
            service("寺庙 An offering", "Lifts the party's spirits, once a day · \(t.prices.offering) 铜钱", "flame", id: "town.offer") { perform("offer") }
        }
    }

    private func pastimes(_ t: TownState) -> some View {
        Section("城里 About town") {
            NavigationLink { AlmsScreen(town: id) } label: {
                Label { line("化缘 Ask for alms", "Once a day: +\(t.prices.alms) 斋饭 if asked well") } icon: { Image(systemName: "hands.and.sparkles") }
            }
            .accessibilityIdentifier("town.alms")
            NavigationLink { RiddleScreen(town: id) } label: {
                Label {
                    line(t.feast ? "元宵灯会 The Lantern Festival" : "灯谜 A lantern riddle",
                         t.feast ? "Three riddles today, at \(t.prices.riddle) 铜钱 each" : "Guess the character for \(t.prices.riddle) 铜钱")
                } icon: { Image(systemName: "lightbulb") }
            }
            .accessibilityIdentifier("town.riddle")
            NavigationLink { ErrandScreen(town: id) } label: {
                Label { line("任务 An errand", "Someone needs help, once a day: get it across in Chinese") } icon: { Image(systemName: "figure.walk") }
            }
            .accessibilityIdentifier("town.errand")
            NavigationLink { RumourScreen(town: id) } label: {
                Label { line("火眼金睛 Fiery Eyes", "One of three villagers is a demon: question them and unmask it for \(t.prices.bounty) 铜钱") } icon: { Image(systemName: "eye") }
            }
            .accessibilityIdentifier("town.eyes")
        }
    }

    private func papers(_ t: TownState) -> some View {
        Section("通关文牒 · 石碑 Papers and the stone") {
            if t.gate {
                NavigationLink { GateScreen(town: id) } label: {
                    Label { line("通关文牒 The gate", "The officer asks to see your travel papers") } icon: { Image(systemName: "seal") }
                }
                .accessibilityIdentifier("town.gate")
            }
            NavigationLink { PassportScreen() } label: {
                Label { line("通关文牒 Your travel rescript", "\(t.seals) of \(t.allSeals) seals") } icon: { Image(systemName: "book.closed") }
            }
            .accessibilityIdentifier("town.passport")
            switch t.stone {
            case "open":
                Label { line("石碑 The roadside stone stands open", t.idiom ?? "") } icon: { Image(systemName: "square.stack.3d.up") }
            case "closed":
                NavigationLink { StoneScreen(town: id) } label: {
                    Label { line("石碑 An old stone by the road", "Half covered in moss") } icon: { Image(systemName: "square.stack.3d.up") }
                }
                .accessibilityIdentifier("town.stone")
            default:
                EmptyView()
            }
        }
    }

    private func service(_ title: String, _ detail: String, _ symbol: String, id: String, _ action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Label { line(title, detail) } icon: { Image(systemName: symbol) }
        }
        .foregroundStyle(.primary)
        .disabled(self.action.busy)
        .accessibilityIdentifier(id)
    }

    private func line(_ title: String, _ detail: String) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(title).font(.headline)
            Text(detail).font(.caption).foregroundStyle(.secondary)
        }
    }
}
