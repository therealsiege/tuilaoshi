import SwiftUI

/// A kingdom's gate (通关文牒): the officer asks four questions, each
/// answered in Chinese. A miss shows the question's English, a second a
/// sample answer; four answered stamps the rescript.
struct GateScreen: View {
    let town: String
    @Environment(Engine.self) private var engine
    @State private var gate: GateState?
    @State private var answer = ""
    @State private var action = TownAction()

    var body: some View {
        List {
            if let g = gate {
                Section {
                    Text("\(g.officer) · \(g.officerEnglish)").font(.caption).foregroundStyle(.secondary)
                    ChineseText(text: g.greeting)
                    Text(g.greetingEnglish).font(.callout).foregroundStyle(.secondary)
                }
                Section("问 \(g.number) of \(g.of)") {
                    ForEach(Array(g.answered.enumerated()), id: \.offset) { i, ask in
                        Label("\(i + 1). \(ask)", systemImage: "checkmark").foregroundStyle(.secondary)
                    }
                    if g.stamped {
                        Text("【 印 】").font(Theme.heading(32)).foregroundStyle(Theme.cinnabar)
                        Text("The officer stamps your rescript with the kingdom's seal, and the court sends \(g.pay ?? 0) 铜钱.")
                            .foregroundStyle(Theme.jade).accessibilityIdentifier("gate.stamped")
                    } else if let ask = g.ask {
                        ChineseText(text: "\(g.number). \(ask)")
                        if let en = g.english { Text(en).font(.callout).foregroundStyle(.secondary) }
                        if let sample = g.sample { Text("e.g. \(sample)").font(.callout).foregroundStyle(Theme.slate) }
                        if g.missed { ChineseText(text: g.officer + "皱了皱眉：“我没听明白，再说一遍。”", size: 16) }
                        TextField("Answer in Chinese", text: $answer).onSubmit { Task { await give() } }
                        Button("Give the answer") { Task { await give() } }.disabled(answer.trimmingCharacters(in: .whitespaces).isEmpty || action.busy)
                        TownTrouble(action: action)
                    }
                }
            } else {
                TownLoading(action: action, load: load)
            }
        }
        .navigationTitle("通关文牒 At the gate")
        .navigationBarTitleDisplayMode(.inline)
        .task { await load() }
    }

    private func load() async {
        await action.run { gate = try await engine.openGate(town) }
    }

    private func give() async {
        let a = answer.trimmingCharacters(in: .whitespaces)
        guard !a.isEmpty else { return }
        await action.run {
            let g = try await engine.answerGate(town, a)
            if !g.missed { answer = "" }
            gate = g
        }
    }
}

/// The travel rescript: every kingdom's seal in order along the road.
struct PassportScreen: View {
    @Environment(Engine.self) private var engine
    @State private var seals: [Seal]?
    @State private var action = TownAction()

    var body: some View {
        List {
            if let seals {
                Section {
                    ForEach(seals) { s in
                        HStack {
                            Text(s.stamped ? "【\(s.name)印】" : s.passed ? "【 \(s.name) 】" : "【 ？？ 】")
                                .font(Theme.heading(18)).foregroundStyle(s.stamped ? Theme.cinnabar : s.passed ? Theme.ochre : .secondary)
                            Text(s.stamped ? s.english : s.passed ? "\(s.english): passed without its seal; its gate still asks" : "A kingdom ahead (tribulation \(s.stage))")
                                .font(.caption).foregroundStyle(.secondary)
                        }
                    }
                } header: {
                    Text("\(seals.filter(\.stamped).count) of \(seals.count) seals")
                }
            } else {
                TownLoading(action: action, load: load)
            }
        }
        .navigationTitle("通关文牒 The rescript")
        .navigationBarTitleDisplayMode(.inline)
        .task { await load() }
    }

    private func load() async {
        await action.run { seals = try await engine.passport() }
    }
}

/// A town's stone: the inscription gives an idiom's meaning, a clue and
/// its first character; typing the whole idiom opens it. Unaided it pays
/// a silver ingot, after asking for the pinyin copper.
struct StoneScreen: View {
    let town: String
    @Environment(Engine.self) private var engine
    @State private var stone: StoneState?
    @State private var typed = ""
    @State private var shut = false
    @State private var action = TownAction()

    var body: some View {
        List {
            if let s = stone {
                Section {
                    Text("Moss covers most of the inscription. You can make out:").foregroundStyle(.secondary)
                    Text(s.inscription).font(.system(size: 34))
                    Text(s.meaning)
                    Text(s.clue).font(.callout).foregroundStyle(.secondary)
                    if let p = s.pinyin { Pinyin.coloured(p).font(.title3.italic()) }
                }
                if s.open {
                    Section {
                        Text(s.idiom ?? "").font(.system(size: 34))
                        if let reward = s.reward {
                            Text("The stone slides open; behind it lies \(reward).").foregroundStyle(Theme.jade)
                        } else {
                            Text("The stone stands open.").foregroundStyle(.secondary)
                        }
                    }
                } else {
                    Section {
                        TextField("Type the whole idiom", text: $typed).font(.title2).onSubmit { Task { await tryIt() } }
                        Button("Try it") { Task { await tryIt() } }.disabled(action.busy)
                        if !s.hinted {
                            Button("Show the pinyin (it then pays copper, not an ingot)") {
                                Task { await action.run { stone = try await engine.stone(town, hint: true) } }
                            }
                            .disabled(action.busy)
                        }
                        TownTrouble(action: action)
                        if shut { Text("The stone stays shut.").foregroundStyle(Theme.ochre) }
                    }
                }
            } else {
                TownLoading(action: action, load: load)
            }
        }
        .navigationTitle("石碑 A stone by the road")
        .navigationBarTitleDisplayMode(.inline)
        .task { await load() }
    }

    private func load() async {
        await action.run { stone = try await engine.stone(town, hint: false) }
    }

    private func tryIt() async {
        await action.run {
            let s = try await engine.openStone(town, typed)
            shut = !s.open
            stone = s
        }
    }
}
