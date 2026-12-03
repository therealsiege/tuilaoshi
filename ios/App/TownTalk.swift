import SwiftUI

/// The town's talks with Claude, through the game's server: haggling, the
/// day's errand, and Fiery Eyes. Signed out, each says what signing in
/// brings; a call that fails says why and costs nothing.

/// A talk's lines, the townsperson's glossed, each with its English.
private struct Talk: View {
    let lines: [TalkLine]
    let them: String

    var body: some View {
        ForEach(Array(lines.enumerated()), id: \.offset) { _, l in
            VStack(alignment: .leading, spacing: 2) {
                Text(l.them ? them : "你 You").font(.caption.bold()).foregroundStyle(l.them ? Theme.ochre : Theme.slate)
                if l.them { ChineseText(text: l.chinese, size: 18) } else { Text(l.chinese).font(.system(size: 18)) }
                if let en = l.english, !en.isEmpty { Text(en).font(.caption).foregroundStyle(.secondary) }
            }
        }
    }
}

/// A box to say something in Chinese, and the button to say it.
private struct SayBox: View {
    let prompt: String
    let busy: String?
    let say: (String) async -> Void
    @State private var text = ""

    var body: some View {
        if let busy {
            HStack { ProgressView(); Text(busy).foregroundStyle(.secondary) }
        } else {
            TextField(prompt, text: $text, axis: .vertical).lineLimit(1...4)
                .accessibilityIdentifier("talk.box")
            Button("Say it") {
                let said = text.trimmingCharacters(in: .whitespacesAndNewlines)
                text = ""
                Task { await say(said) }
            }
            .disabled(text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
        }
    }
}

/// Haggling (讨价还价): the merchant, played by Claude, asks too much for a
/// sack of 斋饭 and bargains in Chinese. Good reasons said politely bring
/// the price down; the price on offer can be taken at any time.
struct HaggleScreen: View {
    let town: String
    @Environment(Engine.self) private var engine
    @Environment(Account.self) private var account
    @State private var haggle: HaggleState?
    @State private var waiting = false
    @State private var trouble: String?

    var body: some View {
        List {
            if let s = account.claude {
                if let h = haggle {
                    Section("商人 The merchant") { Talk(lines: h.lines, them: "商人 Merchant") }
                    Section {
                        Text("Price now: \(h.price) 铜钱 for \(h.bundle) 斋饭").font(.headline)
                        if h.bought {
                            ChineseText(text: "慢走！")
                        } else {
                            if h.roundsLeft > 0 {
                                SayBox(prompt: "Bargain in Chinese", busy: waiting ? "The merchant strokes his beard…" : nil) { await say($0, via: s) }
                            }
                            Button("Buy at \(h.price) 铜钱") { Task { await buy() } }.disabled(waiting)
                        }
                        if let note = h.note { Text(note).foregroundStyle(Theme.ochre) }
                    } footer: {
                        Text(h.bought ? "" : "\(h.roundsLeft) \(h.roundsLeft == 1 ? "round" : "rounds") of bargaining left.")
                    }
                } else if trouble == nil {
                    ProgressView()
                }
            } else {
                Text(ClaudeTrouble.signedOut("Haggling with the merchant, played by Claude,")).foregroundStyle(.secondary)
            }
            if let trouble { Text(trouble).foregroundStyle(Theme.cinnabar).accessibilityIdentifier("claude.trouble") }
        }
        .navigationTitle("讨价还价 Haggling")
        .navigationBarTitleDisplayMode(.inline)
        .task {
            guard let s = account.claude else { return }
            do { haggle = try await engine.startHaggle(town, via: s) } catch { trouble = ClaudeTrouble.explain(error) }
        }
    }

    private func say(_ said: String, via s: ClaudeSession) async {
        waiting = true
        defer { waiting = false }
        do { haggle = try await engine.haggleSay(town, said, via: s); trouble = nil } catch { trouble = ClaudeTrouble.explain(error) }
    }

    private func buy() async {
        do { haggle = try await engine.haggleBuy(town) } catch { trouble = error.localizedDescription }
    }
}

/// An errand (任务): a person in town, played by Claude, and a goal whose
/// points the learner gets across in Chinese. Starting it spends the
/// town's errand for the day.
struct ErrandScreen: View {
    let town: String
    @Environment(Engine.self) private var engine
    @Environment(Account.self) private var account
    @State private var errand: ErrandState?
    @State private var started = false
    @State private var waiting = false
    @State private var trouble: String?

    var body: some View {
        List {
            if let s = account.claude {
                if let note = errand?.note {
                    Text(note).foregroundStyle(Theme.ochre)
                } else if let e = errand, let name = e.name {
                    Section("目标 The goal") {
                        ChineseText(text: e.goal ?? "")
                        Text(e.goalEnglish ?? "").font(.callout).foregroundStyle(.secondary)
                        ForEach(e.points ?? [], id: \.self) { p in
                            Label("\(p.chinese)  \(p.english)", systemImage: p.done ? "checkmark.square" : "square")
                                .foregroundStyle(p.done ? Theme.jade : .secondary)
                        }
                    }
                    Section("\(e.role ?? "") \(name) · \(e.roleEnglish ?? "")") { Talk(lines: e.lines ?? [], them: name) }
                    Section {
                        if e.finished == true {
                            Text("任务完成！\(name) thanks you: +\(e.reward ?? 0) 铜钱, and the party's spirits lift.").foregroundStyle(Theme.jade)
                        } else if e.over == true {
                            Text("\(name) has someone else to see to. The errand is left undone; try another tomorrow.").foregroundStyle(Theme.ochre)
                        } else {
                            SayBox(prompt: "Say it in Chinese", busy: waiting ? "\(name) thinks…" : nil) { await say($0, via: s) }
                        }
                    } footer: {
                        if e.over != true { Text("\(e.turnsLeft ?? 0) things left to say before \(name) moves on.") }
                    }
                } else if !started {
                    Section {
                        Text("Someone in town needs an errand done. Starting it spends today's errand here.").foregroundStyle(.secondary)
                        Button("Start the errand") { Task { await start(via: s) } }
                    }
                } else if trouble == nil {
                    ProgressView()
                }
            } else {
                Text(ClaudeTrouble.signedOut("Errands, with a townsperson played by Claude,")).foregroundStyle(.secondary)
            }
            if let trouble { Text(trouble).foregroundStyle(Theme.cinnabar).accessibilityIdentifier("claude.trouble") }
        }
        .navigationTitle("任务 An errand")
        .navigationBarTitleDisplayMode(.inline)
    }

    private func start(via s: ClaudeSession) async {
        started = true
        do { errand = try await engine.startErrand(town, via: s) } catch { started = false; trouble = ClaudeTrouble.explain(error) }
    }

    private func say(_ said: String, via s: ClaudeSession) async {
        waiting = true
        defer { waiting = false }
        do { errand = try await engine.errandSay(town, said, via: s); trouble = nil } catch { trouble = ClaudeTrouble.explain(error) }
    }
}

/// 火眼金睛 Fiery Eyes: three villagers, played by Claude, questioned in
/// Chinese; one is a demon whose story can't be true. Accuse the demon
/// for the bounty; accuse an innocent and it slips away.
struct RumourScreen: View {
    let town: String
    @Environment(Engine.self) private var engine
    @Environment(Account.self) private var account
    @State private var rumour: RumourState?
    @State private var who = 0
    @State private var waiting = false
    @State private var english = false
    @State private var trouble: String?
    @State private var fighting: BattleStart?
    @State private var fought = false

    var body: some View {
        List {
            if let s = account.claude {
                if let note = rumour?.note {
                    Text(note).foregroundStyle(Theme.ochre)
                } else if let r = rumour, let villagers = r.villagers {
                    Section(r.title.map { "\($0) · \(r.english ?? "")" } ?? "") {
                        ChineseText(text: r.situation ?? "")
                        if english { Text(r.situationEnglish ?? "").font(.callout).foregroundStyle(.secondary) }
                        Text("大家都知道 Everyone knows:").font(.caption.bold())
                        ForEach(Array((r.facts ?? []).enumerated()), id: \.offset) { i, f in
                            ChineseText(text: "· " + f, size: 17)
                            if english, let en = r.factsEnglish, i < en.count { Text(en[i]).font(.caption).foregroundStyle(.secondary) }
                        }
                    }
                    if let v = r.verdict {
                        verdict(v)
                    } else {
                        Section {
                            Picker("Question", selection: $who) {
                                ForEach(villagers.indices, id: \.self) { i in Text(villagers[i].name).tag(i) }
                            }
                            .pickerStyle(.segmented)
                            let v = villagers[min(who, villagers.count - 1)]
                            Text("\(v.name) \(v.role) · \(v.english)").font(.caption).foregroundStyle(.secondary)
                            ForEach(v.talks, id: \.self) { x in
                                Text("你：\(x.question)")
                                ChineseText(text: "\(v.name)：\(x.answer)", size: 17)
                                if english, let en = x.english { Text(en).font(.caption).foregroundStyle(.secondary) }
                            }
                            if r.questionsLeft > 0 {
                                SayBox(prompt: "问\(v.name) Ask in Chinese", busy: waiting ? "\(v.name) thinks…" : nil) { await ask($0, via: s) }
                            }
                        } footer: {
                            Text("\(r.questionsLeft) \(r.questionsLeft == 1 ? "question" : "questions") left across all three.")
                        }
                        Section("Which one is the demon?") {
                            ForEach(villagers.indices, id: \.self) { i in
                                Button("Accuse \(villagers[i].name)") { Task { await accuse(i) } }.disabled(waiting)
                            }
                        }
                    }
                } else if trouble == nil {
                    ProgressView()
                }
            } else {
                Text(ClaudeTrouble.signedOut("Questioning villagers, played by Claude,")).foregroundStyle(.secondary)
            }
            if let trouble { Text(trouble).foregroundStyle(Theme.cinnabar).accessibilityIdentifier("claude.trouble") }
        }
        .navigationTitle("火眼金睛 Fiery Eyes")
        .navigationBarTitleDisplayMode(.inline)
        .fullScreenCover(item: $fighting) { start in
            BattleView(start: start) {
                fighting = nil
                fought = true
                await engine.refresh()
            }
            .environment(engine)
        }
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) { Toggle("English", isOn: $english).toggleStyle(.button) }
        }
        .task {
            guard let s = account.claude else { return }
            do { rumour = try await engine.openRumour(town, via: s) } catch { trouble = ClaudeTrouble.explain(error) }
        }
    }

    private func verdict(_ v: RumourState.Verdict) -> some View {
        Section {
            if v.right {
                Text("火眼金睛！\(v.demon)'s disguise splits open: a demon! +\(v.bounty) 铜钱").foregroundStyle(Theme.jade)
            } else {
                Text("\(v.accused) is only a villager. In the fuss, \(v.demon) slips away: it was the demon. The party's spirits sink.")
                    .foregroundStyle(Theme.ochre)
            }
            Text("破绽 The flaw in its story").font(.caption.bold())
            ChineseText(text: v.lie, size: 17)
            ChineseText(text: v.flaw, size: 17)
            Text(v.flawEnglish).font(.caption).foregroundStyle(.secondary)
            if let foe = v.foe {
                if fought {
                    Text("You fought \(foe), its true form.").foregroundStyle(.secondary)
                } else {
                    Text("It shows its true form, \(foe) \(v.foeEnglish ?? "")!").foregroundStyle(Theme.cinnabar)
                    Button("Fight \(foe)") { fighting = .unmasked(town) }
                        .accessibilityIdentifier("rumour.fight")
                }
            } else if v.core {
                Text("It flees unmasked, dropping a demon core (妖丹).").foregroundStyle(Theme.jade)
            }
        }
    }

    private func ask(_ q: String, via s: ClaudeSession) async {
        waiting = true
        defer { waiting = false }
        do { rumour = try await engine.askVillager(town, who, q, via: s); trouble = nil } catch { trouble = ClaudeTrouble.explain(error) }
    }

    private func accuse(_ i: Int) async {
        do { rumour = try await engine.accuse(town, i) } catch { trouble = error.localizedDescription }
    }
}
