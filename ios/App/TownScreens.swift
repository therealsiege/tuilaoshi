import SwiftUI

/// A request on the notice board: a notice to read and a question about
/// it (its English only once answered), something to write for Claude to
/// grade, or a hunt for soldiers on the road.
struct QuestScreen: View {
    let town: String
    let quest: String
    @Environment(Engine.self) private var engine
    @Environment(Account.self) private var account
    @State private var notice: QuestNotice?
    @State private var answer: QuestAnswer?
    @State private var picked: String?
    @State private var written = ""
    @State private var grade: WriteGrade?
    @State private var sending = false
    @State private var note: String?
    @State private var action = TownAction()

    var body: some View {
        List {
            if let n = notice {
                Section {
                    Text("\(n.giver) · \(n.giverEnglish)").font(.caption).foregroundStyle(.secondary)
                    ChineseText(text: n.text)
                    if let en = answer?.english ?? n.english { Text(en).font(.callout).foregroundStyle(.secondary) }
                }
                if let closed = n.closed {
                    Text(closed).foregroundStyle(Theme.ochre)
                } else {
                    switch n.kind {
                    case "write": writing(n)
                    case "hunt": hunting(n)
                    default: reading(n)
                    }
                }
                if let note { Text(note).foregroundStyle(Theme.ochre).accessibilityIdentifier("quest.note") }
                TownTrouble(action: action)
            } else {
                TownLoading(action: action, load: load)
            }
        }
        .navigationTitle(notice?.title ?? "告示 A notice")
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            if let n = notice {
                ToolbarItem(placement: .topBarTrailing) {
                    Button { Speaker.chinese(n.text) } label: { Image(systemName: "speaker.wave.2") }
                        .accessibilityLabel("Read the notice aloud")
                }
            }
        }
        .task { await load() }
    }

    private func load() async {
        await action.run { notice = try await engine.openQuest(town, quest) }
    }

    @ViewBuilder private func reading(_ n: QuestNotice) -> some View {
        Section {
            ChineseText(text: n.question ?? "", size: 18)
            ForEach(n.choices ?? [], id: \.self) { c in
                Button { Task { await choose(c) } } label: {
                    HStack {
                        Text(c)
                        Spacer()
                        if let a = answer, c == a.right { Image(systemName: "checkmark").foregroundStyle(Theme.jade) }
                        else if answer != nil, c == picked { Image(systemName: "xmark").foregroundStyle(Theme.cinnabar) }
                    }
                }
                .disabled(answer != nil || action.busy)
                .accessibilityIdentifier("quest.choice")
            }
        } footer: {
            Text("Answer right for +\(n.pay) 铜钱. A wrong answer closes the notice until tomorrow.")
        }
        if let a = answer {
            Text(a.correct ? "Right! \(n.giver) pays you \(a.pay) 铜钱." : "Not quite. Come back tomorrow and read it again.")
                .foregroundStyle(a.correct ? Theme.jade : Theme.ochre)
                .accessibilityIdentifier("quest.result")
        }
    }

    private func choose(_ c: String) async {
        await action.run {
            answer = try await engine.answerQuest(town, quest, choice: c)
            picked = c
        }
    }

    @ViewBuilder private func writing(_ n: QuestNotice) -> some View {
        Section {
            if let s = account.claude {
                TextField("Write in Chinese", text: $written, axis: .vertical).lineLimit(2...6)
                    .disabled(grade.map { $0.score > 0 } ?? false)
                Button(sending ? "\(n.giver) reads it…" : "Send") {
                    Task { await send(via: s) }
                }
                .disabled(sending || written.trimmingCharacters(in: .whitespaces).isEmpty || (grade?.score ?? 0) > 0)
            } else {
                Text(ClaudeTrouble.signedOut("Writing requests are graded by Claude, which")).foregroundStyle(.secondary)
            }
        } footer: {
            Text("Up to +\(n.pay) 铜钱 when \(n.giver) is pleased with it.")
        }
        if let g = grade {
            Section {
                Text(g.score > 0 ? "\(n.giver) is pleased and pays you \(g.pay) 铜钱." : "Not yet: edit it and send again.")
                    .foregroundStyle(g.score > 0 ? Theme.jade : Theme.ochre)
                Text(g.feedback).font(.callout)
            }
        }
    }

    private func send(via s: ClaudeSession) async {
        sending = true
        defer { sending = false }
        do { grade = try await engine.writeQuest(town, quest, text: written, via: s); note = nil } catch { note = ClaudeTrouble.explain(error) }
    }

    @ViewBuilder private func hunting(_ n: QuestNotice) -> some View {
        Section {
            Text("Hunt: \(n.target ?? "") \(n.targetEnglish ?? "") × \(n.count ?? 1) · reward \(n.pay) 铜钱")
            switch n.status {
            case "collect":
                Button("Collect your reward") { Task { await hunt() } }
            case "hunting":
                Text("Under way: \(n.beaten ?? 0) of \(n.count ?? 1) beaten on the road's wild ground.").foregroundStyle(.secondary)
            default:
                Button("Accept the hunt") { Task { await hunt() } }
            }
        }
    }

    private func hunt() async {
        await action.run {
            note = try await engine.huntQuest(town, quest)
            notice = try await engine.openQuest(town, quest)
        }
    }
}

/// The store: ask for what you want, choosing the measure word.
struct BuyScreen: View {
    let town: String
    let sandals: Bool
    @Environment(Engine.self) private var engine
    @State private var ask: PurchaseAsk?
    @State private var result: PurchaseResult?
    @State private var picked: String?
    @State private var action = TownAction()

    var body: some View {
        List {
            Section {
                Text("The shopkeeper looks up: 要什么？ Say it with the right measure word.").foregroundStyle(.secondary)
                if let ask { ChineseText(text: result?.said ?? ask.asked, size: 24) }
            }
            if let ask {
                Section("量词 Measure word") {
                    ForEach(ask.choices, id: \.self) { m in
                        Button { Task { await buy(m) } } label: {
                            HStack {
                                Text(m).font(.title2)
                                Spacer()
                                if let r = result, m == r.right { Image(systemName: "checkmark").foregroundStyle(Theme.jade) }
                                else if result != nil, m == picked { Image(systemName: "xmark").foregroundStyle(Theme.cinnabar) }
                            }
                        }
                        .disabled(result != nil || action.busy)
                        .accessibilityIdentifier("measure.\(m)")
                    }
                }
            }
            if let r = result {
                Section {
                    if !r.correct, let laugh = r.laugh {
                        ChineseText(text: laugh)
                        if let en = r.laughEnglish { Text(en).font(.callout).foregroundStyle(.secondary) }
                    } else if r.correct && r.sold != false {
                        ChineseText(text: "老板：好嘞！")
                    }
                    if r.sold == false {
                        ChineseText(text: "老板摇摇头：“钱不够啊。”")
                        Text("The shopkeeper shakes his head: that isn't enough money.").font(.callout).foregroundStyle(.secondary)
                    }
                    Text(r.note).foregroundStyle(Theme.ochre).accessibilityIdentifier("buy.note")
                }
            }
            if ask == nil {
                TownLoading(action: action, load: load)
            } else {
                TownTrouble(action: action)
            }
        }
        .navigationTitle(sandals ? "草鞋 Straw sandals" : "杂货铺 The store")
        .navigationBarTitleDisplayMode(.inline)
        .task { await load() }
    }

    private func load() async {
        await action.run { ask = try await engine.openPurchase(town, sandals: sandals) }
    }

    private func buy(_ m: String) async {
        await action.run {
            result = try await engine.purchase(town, measure: m)
            picked = m
        }
    }
}

/// Asking for alms (化缘): three things to say; the fitting, polite one
/// brings 斋饭 and lifts the party's spirits. Once a day in each town.
struct AlmsScreen: View {
    let town: String
    @Environment(Engine.self) private var engine
    @State private var scene: AlmsScene?
    @State private var result: AlmsResult?
    @State private var picked: Int?
    @State private var action = TownAction()

    var body: some View {
        List {
            if let note = scene?.note {
                Text(note).foregroundStyle(Theme.ochre).accessibilityIdentifier("alms.note")
            } else if let s = scene, let text = s.text {
                Section {
                    ChineseText(text: text)
                    if let r = result { Text(r.english).font(.callout).foregroundStyle(.secondary) }
                }
                Section("你说 You say") {
                    ForEach(Array((s.choices ?? []).enumerated()), id: \.offset) { i, c in
                        Button { Task { await ask(i) } } label: {
                            VStack(alignment: .leading, spacing: 4) {
                                HStack {
                                    ChineseText(text: c, size: 18)
                                    Spacer()
                                    if let r = result, i == r.right { Image(systemName: "checkmark").foregroundStyle(Theme.jade) }
                                    else if result != nil, i == picked { Image(systemName: "xmark").foregroundStyle(Theme.cinnabar) }
                                }
                                if let r = result, i < r.choicesEnglish.count {
                                    Text(r.choicesEnglish[i]).font(.caption).foregroundStyle(.secondary)
                                }
                            }
                        }
                        .disabled(result != nil || action.busy)
                        .accessibilityIdentifier("alms.choice")
                    }
                }
                TownTrouble(action: action)
                if let r = result {
                    Section {
                        if r.fitting, let thanks = r.thanks {
                            ChineseText(text: thanks)
                            Text(r.thanksEnglish ?? "").font(.callout).foregroundStyle(.secondary)
                            Text("+\(r.food ?? 0) 斋饭, and the party's spirits lift.").foregroundStyle(Theme.jade)
                        } else {
                            Text("They frown and turn away. A monk asks humbly; try again tomorrow.").foregroundStyle(Theme.ochre)
                        }
                    }
                }
            } else {
                TownLoading(action: action, load: load)
            }
        }
        .navigationTitle("化缘 Asking for alms")
        .navigationBarTitleDisplayMode(.inline)
        .task { await load() }
    }

    private func load() async {
        await action.run { scene = try await engine.openAlms(town) }
    }

    private func ask(_ i: Int) async {
        await action.run {
            result = try await engine.askAlms(town, i)
            picked = i
        }
    }
}

/// A lantern riddle (灯谜): a character described by its parts, guessed by
/// typing it. Three wrong guesses show the answer.
struct RiddleScreen: View {
    let town: String
    @Environment(Engine.self) private var engine
    @State private var riddle: RiddleState?
    @State private var guess = ""
    @State private var missed: String?
    @State private var action = TownAction()

    var body: some View {
        List {
            if let note = riddle?.note {
                Text(note).foregroundStyle(Theme.ochre)
            } else if let r = riddle, let text = r.riddle {
                Section {
                    Text("A paper lantern sways, a riddle on it. 猜一个字: guess the character.").foregroundStyle(.secondary)
                    ChineseText(text: "谜面：" + text, size: 22)
                }
                if r.over {
                    Section {
                        HStack {
                            Text("谜底：\(r.answer ?? "")").font(.title)
                            Pinyin.coloured(r.pinyin ?? "").font(.title3.italic())
                        }
                        Text(r.english ?? "")
                        Text(r.explain ?? "").font(.callout).foregroundStyle(.secondary)
                        Text(r.solved ? "猜中了！The lantern keeper pays you \(r.pay) 铜钱." : "The lantern keeper smiles and tells you the answer.")
                            .foregroundStyle(r.solved ? Theme.jade : Theme.ochre)
                            .accessibilityIdentifier("riddle.result")
                    }
                } else {
                    Section {
                        TextField("Type the character", text: $guess).font(.title2)
                            .onSubmit { Task { await guessIt() } }
                            .accessibilityIdentifier("riddle.guess")
                        Button("Guess") { Task { await guessIt() } }.disabled(guess.trimmingCharacters(in: .whitespaces).isEmpty || action.busy)
                        TownTrouble(action: action)
                        if let missed { Text(missed).foregroundStyle(Theme.ochre) }
                    } footer: {
                        Text("\(r.triesLeft) \(r.triesLeft == 1 ? "try" : "tries") left · +\(r.pay) 铜钱 if guessed")
                    }
                }
            } else {
                TownLoading(action: action, load: load)
            }
        }
        .navigationTitle(riddle?.feast == true ? "元宵灯会 The Lantern Festival" : "灯谜 A lantern riddle")
        .navigationBarTitleDisplayMode(.inline)
        .task { await load() }
    }

    private func load() async {
        await action.run { riddle = try await engine.openRiddle(town) }
    }

    private func guessIt() async {
        let g = guess.trimmingCharacters(in: .whitespaces)
        guard !g.isEmpty else { return }
        await action.run {
            let r = try await engine.guessRiddle(town, g)
            missed = r.over || r.solved ? nil : "Not \(g)."
            riddle = r
            guess = ""
        }
    }
}
