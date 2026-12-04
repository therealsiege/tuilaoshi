import SwiftUI

/// The level check, as the engine's LevelCheck() reports it (mobile/assess.go).
struct LevelCheck: Decodable, Equatable, Sendable {
    struct Skill: Decodable, Equatable, Sendable { let name: String; let levels: String? }
    struct Result: Decodable, Equatable, Sendable { let skill: String; let label: String; let right: Int; let asked: Int }
    let skills: [Skill]
    let passMark: Int
    let perLevel: Int
    let early: Bool?
    let skill: Int
    let level: Int?
    let chinese: String?
    let pinyin: String?
    let prompt: String?
    let choices: [String]?
    let last: String?
    let finished: Bool?
    let results: [Result]?
    let saveError: String?
    let known: Int?
    let marked: Int
    let estimate: Int?

    var asking: Bool { prompt != nil && finished != true }
}

extension Engine {
    func levelCheck() async throws -> LevelCheck { try await decode(LevelCheck.self) { h, e in h.core.levelCheck(e) } }
    func startCheck() async throws -> LevelCheck { try await decode(LevelCheck.self) { h, e in h.core.startCheck(e) } }
    func checkAnswer(_ i: Int) async throws -> LevelCheck { try await decode(LevelCheck.self) { h, e in h.core.checkAnswer(i, error: e) } }
    func saveCheckAgain() async throws -> LevelCheck { try await decode(LevelCheck.self) { h, e in h.core.saveCheckAgain(e) } }
    func markKnown() async throws -> LevelCheck { try await decode(LevelCheck.self) { h, e in h.core.markKnown(e) } }
    func leaveCheck() async { try? await call { h in h.core.leaveCheck() } }
}

/// 测 The level check: for each skill a short staircase from HSK3, up a
/// level after enough right and down otherwise, as on the Mac. Results
/// replace the assessment table in overview.md. Early learners see the
/// word's pinyin from the start; others tap 拼音.
struct LevelCheckScreen: View {
    @Environment(Engine.self) private var engine
    @State private var check: LevelCheck?
    @State private var pinyin: Bool?
    @State private var failed: String?

    private var showPinyin: Bool { pinyin ?? (check?.early == true) }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                if let failed { Text(failed).foregroundStyle(Theme.cinnabar) }
                if let c = check {
                    if c.asking { question(c) } else if c.finished == true { results(c) } else { intro(c) }
                } else if failed == nil {
                    ProgressView()
                }
            }
            .padding()
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        .navigationTitle("测 Level check")
        .task { await run { try await engine.levelCheck() } }
        .onDisappear { if check?.asking == true { Task { await engine.leaveCheck() } } }
    }

    private func intro(_ c: LevelCheck) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            Text("A short diagnostic: for each skill it starts at HSK3, moves up a level after \(c.passMark) of \(c.perLevel) right and down otherwise, and finds where you are. Results replace the assessment table in the wiki's overview.")
                .font(.subheadline)
            ForEach(c.skills, id: \.name) { s in
                LabeledContent(s.name, value: s.levels ?? "not enough cards")
            }
            Button { Task { await run { try await engine.startCheck() } } } label: {
                Text("开始 Start").frame(maxWidth: .infinity, minHeight: 36)
            }
            .buttonStyle(.borderedProminent).tint(Theme.jade)
            .accessibilityIdentifier("check.start")
            mockDoor
        }
    }

    private var mockDoor: some View {
        NavigationLink { MockTestScreen() } label: {
            Label("模拟考 Mock test: a timed HSK4 or HSK5 paper, about 15 minutes", systemImage: "timer")
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(12)
                .background(.background.secondary, in: .rect(cornerRadius: 12))
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("check.mock")
    }

    private func question(_ c: LevelCheck) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack {
                Text("\(c.skills[c.skill].name) · skill \(c.skill + 1) of \(c.skills.count)").font(.headline)
                Spacer()
                Text("HSK\(c.level ?? 0)").font(.caption.bold()).foregroundStyle(Theme.slate)
            }
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("check.skill")
            HStack(alignment: .bottom) {
                VStack(alignment: .leading, spacing: 0) {
                    if showPinyin, let p = c.pinyin { Pinyin.coloured(p).font(.callout) }
                    Text(c.chinese ?? "").font(.system(size: 40)).accessibilityIdentifier("check.chinese")
                }
                Spacer()
                Toggle("拼音", isOn: Binding(get: { showPinyin }, set: { pinyin = $0 }))
                    .toggleStyle(.button).font(.caption)
                    .accessibilityIdentifier("check.pinyin")
            }
            Text(c.prompt ?? "").font(.subheadline).foregroundStyle(.secondary)
            ForEach(Array((c.choices ?? []).enumerated()), id: \.offset) { i, choice in
                Button { Task { await run { try await engine.checkAnswer(i) } } } label: {
                    Text(choice).frame(maxWidth: .infinity, minHeight: 36)
                }
                .buttonStyle(.bordered).tint(Theme.slate)
                .accessibilityIdentifier("check.choice.\(i)")
            }
            if let last = c.last, !last.isEmpty {
                Text("Last: \(last)").font(.footnote).foregroundStyle(last.hasPrefix("✓") ? Theme.jade : Theme.cinnabar)
            }
            Text("Leaving stops the check; nothing is saved.").font(.caption).foregroundStyle(.secondary)
        }
    }

    private func results(_ c: LevelCheck) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            Text("结果 Results").font(Theme.heading(22))
            ForEach(c.results ?? [], id: \.skill) { r in
                LabeledContent(r.skill) {
                    VStack(alignment: .trailing) {
                        Text(r.label).foregroundStyle(Theme.jade)
                        if r.asked > 0 { Text("\(r.right)/\(r.asked) right").font(.caption).foregroundStyle(.secondary) }
                    }
                }
            }
            .accessibilityIdentifier("check.results")
            if let e = c.saveError {
                Text("Couldn't update the overview: \(e)").font(.footnote).foregroundStyle(Theme.cinnabar)
                Button("Save again") { Task { await run { try await engine.saveCheckAgain() } } }
                    .buttonStyle(.bordered)
                    .accessibilityIdentifier("check.saveAgain")
            } else {
                Text("Saved to the wiki's overview (Current Level Assessment).").font(.footnote).foregroundStyle(.secondary)
            }
            if c.marked >= 0 {
                Text("\(c.marked) words marked known: they leave today's reviews and come back over the next two months.")
                    .font(.callout).foregroundStyle(Theme.jade)
            } else if let n = c.known, n > 0 {
                Text("Mark the \(n) characters and words at or below your level as known? They leave today's reviews and come back spread over the next two months. Words you've reviewed keep their schedule.")
                    .font(.footnote)
                Button("Mark \(n) known") { Task { await run { try await engine.markKnown() } } }
                    .buttonStyle(.bordered).tint(Theme.ochre)
                    .accessibilityIdentifier("check.markKnown")
            }
            Button("Check again") { Task { await run { try await engine.startCheck() } } }.buttonStyle(.bordered)
            mockDoor
        }
    }

    private func run(_ get: () async throws -> LevelCheck) async {
        let before = check
        do {
            let c = try await get()
            if before?.asking == true, let last = c.last { (last.hasPrefix("✓") ? Cue.right : Cue.wrong).play() }
            check = c
            failed = nil
        } catch {
            failed = "Couldn't run the level check: \(error.localizedDescription)"
        }
    }
}

/// Camp's doors to the collection, the shrine, the level check and the mock test.
struct ChecksPanel: View {
    private let doors: [(id: String, title: String, subtitle: String, symbol: String)] = [
        ("collection", "图鉴 Collection", "Enemies beaten and characters mastered, in sets that pay", "square.grid.3x3"),
        ("shrine", "土地庙 The Earth God's shrine", "Gear for the coins your study earns", "building.columns.fill"),
        ("check", "测 Level check", "Find your HSK level, skill by skill", "chart.bar"),
        ("mock", "模拟考 Mock test", "A timed HSK4 or HSK5 paper", "timer"),
    ]

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            Text("土地公 The Earth God").font(Theme.heading(20))
            ForEach(doors, id: \.id) { d in
                NavigationLink { screen(d.id) } label: {
                    Label {
                        VStack(alignment: .leading) {
                            Text(d.title).font(.headline)
                            Text(d.subtitle).font(.subheadline).foregroundStyle(.secondary)
                        }
                    } icon: {
                        Image(systemName: d.symbol).foregroundStyle(Theme.ochre)
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding()
                    .background(.background.secondary, in: .rect(cornerRadius: 12))
                }
                .buttonStyle(.plain)
                .accessibilityIdentifier("door.\(d.id)")
            }
        }
    }

    @ViewBuilder private func screen(_ id: String) -> some View {
        switch id {
        case "collection": CollectionScreen()
        case "shrine": ShrineScreen()
        case "check": LevelCheckScreen()
        default: MockTestScreen()
        }
    }
}
