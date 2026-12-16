import SwiftUI
import UIKit

/// The card collection, as the engine's Collection() reports it (mobile/collection.go).
struct CardCollection: Decodable, Equatable, Sendable {
    struct Member: Decodable, Equatable, Sendable {
        let chinese: String?
        let pinyin: String?
        let english: String?
        let portrait: String?
        let got: Bool
    }
    struct CardSet: Decodable, Equatable, Sendable, Identifiable {
        let id: String
        let name: String
        let have: Int
        let total: Int
        let reward: String
        let complete: Bool
        let claimed: Bool
        let owed: Int?       // characters mastered since the claim
        let owedPay: String?
        let members: [Member]
        let more: Int?
    }
    struct Tab: Decodable, Equatable, Sendable {
        let name: String
        let english: String
        let done: Int
        let sets: [CardSet]
    }
    let tabs: [Tab]
    let note: String?
    let noteErr: Bool?
    let paid: Bool?
}

/// The Earth God's shrine, as the engine's Shrine() reports it.
struct ShrineShelf: Decodable, Equatable, Sendable {
    struct Item: Decodable, Equatable, Sendable, Identifiable {
        let id: String
        let name: String
        let pinyin: String?
        let english: String
        let slot: String
        let slotName: String
        let desc: String
        let state: String // worn, owned, later, craft or sale
        let price: String?
        let recipe: String?
        let opens: Int?
    }
    struct Worn: Decodable, Equatable, Sendable { let slotName: String; let name: String?; let english: String? }
    struct Pilgrim: Decodable, Equatable, Sendable {
        let title: String
        let titleEnglish: String
        let hp: Int
        let damage: Int
        let worn: [Worn]
        let effects: [String]
    }
    let tongqian: Int
    let yuanbao: Int
    let items: [Item]
    let materials: [String]
    let pilgrim: Pilgrim
    let note: String?
    let noteErr: Bool?
    let coins: Bool?
}

extension Engine {
    func collection() async throws -> CardCollection { try await decode(CardCollection.self) { h, e in h.core.collection(e) } }
    func claimSet(tab: Int, id: String) async throws -> CardCollection {
        try await decode(CardCollection.self) { h, e in h.core.claimSet(tab, setID: id, error: e) }
    }
    func shrine() async throws -> ShrineShelf { try await decode(ShrineShelf.self) { h, e in h.core.shrine(e) } }
    func shrineAct(_ id: String) async throws -> ShrineShelf { try await decode(ShrineShelf.self) { h, e in h.core.shrineAct(id, error: e) } }
}

/// A name with its pinyin above it and its English below, for early learners.
struct Glossed: View {
    let chinese: String
    var pinyin: String?
    var english: String?
    var size: CGFloat = 20

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if let p = pinyin, !p.isEmpty { Pinyin.coloured(p).font(.caption2) }
            Text(chinese).font(.system(size: size))
            if let e = english, !e.isEmpty { Text(e).font(.caption).foregroundStyle(.secondary) }
        }
    }
}

/// 图鉴: every enemy beaten and every character mastered is a card, in sets
/// by region and by radical family. A completed set pays once, when claimed.
struct CollectionScreen: View {
    @Environment(Engine.self) private var engine
    @State private var book: CardCollection?
    @State private var tab = 0
    @State private var failed: String?

    var body: some View {
        List {
            Section {
                Text("Every enemy beaten and every character mastered is a card. Complete a set to claim its reward.")
                    .font(.footnote).foregroundStyle(.secondary)
                if let book {
                    Picker("Half", selection: $tab) {
                        ForEach(Array(book.tabs.enumerated()), id: \.offset) { i, t in
                            Text("\(t.name) \(t.english) \(t.done)/\(t.sets.count)").tag(i)
                        }
                    }
                    .pickerStyle(.segmented)
                    .accessibilityIdentifier("collection.tab")
                }
                if let failed { Text(failed).font(.footnote).foregroundStyle(Theme.cinnabar) }
            }
            if let book, tab < book.tabs.count {
                if book.tabs[tab].sets.isEmpty { Text("Nothing to collect yet.").foregroundStyle(.secondary) }
                ForEach(Array(book.tabs[tab].sets.enumerated()), id: \.element.id) { i, s in
                    setSection(s, index: i)
                }
            } else if book == nil && failed == nil { // a paid claim can come back with no sets: its note says why
                ProgressView()
            }
        }
        .safeAreaInset(edge: .bottom) {
            if let note = book?.note {
                Text(note).font(.callout).foregroundStyle(book?.noteErr == true ? Theme.cinnabar : Theme.jade)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding()
                    .background(.bar)
                    .accessibilityIdentifier("collection.note")
            }
        }
        .navigationTitle("图鉴 Collection")
        .task { await load { try await engine.collection() } }
        .sensoryFeedback(.success, trigger: book?.paid == true ? book?.note : nil)
    }

    private func setSection(_ s: CardCollection.CardSet, index: Int) -> some View {
        Section {
            claimButton(s, index: index)
            if tab == 0 {
                ForEach(Array(s.members.enumerated()), id: \.offset) { _, m in enemy(m) }
            } else {
                FlowLayout(spacing: 8, lineSpacing: 8) {
                    ForEach(Array(s.members.enumerated()), id: \.offset) { _, m in
                        VStack(spacing: 0) {
                            if let p = m.pinyin, !p.isEmpty { Pinyin.coloured(p).font(.caption2) } else { Text(" ").font(.caption2) }
                            Text(m.chinese ?? "").font(.title2).foregroundStyle(m.got ? .primary : .tertiary)
                        }
                    }
                }
                if let more = s.more { Text("…and \(more) more").font(.caption).foregroundStyle(.secondary) }
                Text("Bright characters are mastered; review the dim ones to complete the family.")
                    .font(.caption).foregroundStyle(.secondary)
            }
        } header: {
            HStack {
                Text(s.name)
                Spacer()
                Text("\(s.have)/\(s.total) · \(s.reward)").monospacedDigit()
            }
        }
    }

    @ViewBuilder private func enemy(_ m: CardCollection.Member) -> some View {
        if m.got, let name = m.chinese {
            HStack(spacing: 10) {
                if let p = m.portrait, let img = UIImage(named: p) {
                    Image(uiImage: img).resizable().scaledToFill().frame(width: 40, height: 40).clipShape(.rect(cornerRadius: 6))
                }
                Glossed(chinese: name, pinyin: m.pinyin, english: m.english)
            }
        } else {
            Text("？？？  not yet met in battle").foregroundStyle(.secondary)
        }
    }

    private func claimButton(_ s: CardCollection.CardSet, index: Int) -> some View {
        Button {
            Task { await load { try await engine.claimSet(tab: tab, id: s.id) } }
        } label: {
            if let n = s.owed, n > 0 {
                Label("Claim \(n) new: \(s.owedPay ?? "")", systemImage: "star.fill")
            } else {
                Label(s.claimed ? "Claimed" : s.complete ? "Claim \(s.reward)" : "\(s.total - s.have) more to complete",
                      systemImage: s.claimed ? "checkmark.seal.fill" : s.complete ? "star.fill" : "circle.dashed")
            }
        }
        .tint((s.owed ?? 0) > 0 ? Theme.ochre : s.claimed ? Theme.jade : s.complete ? Theme.ochre : Theme.slate)
        .accessibilityIdentifier("collection.claim.\(tab).\(index)")
    }

    private func load(_ get: () async throws -> CardCollection) async {
        do {
            let b = try await get()
            if b.paid == true { Cue.coins.play() }
            book = b
            failed = nil
        } catch {
            failed = "Couldn't open the collection: \(error.localizedDescription)"
        }
    }
}

/// 土地庙: the Earth God trades gear for the coins study earns. Gear helps
/// in battle; it never changes reviews.
struct ShrineScreen: View {
    @Environment(Engine.self) private var engine
    @State private var shelf: ShrineShelf?
    @State private var failed: String?

    var body: some View {
        List {
            if let s = shelf {
                Section {
                    Text("The Earth God trades gear for the coins your study earns. Gear helps in battle; it never changes your reviews.")
                        .font(.footnote).foregroundStyle(.secondary)
                    Text("\(s.tongqian) 铜钱 copper · \(s.yuanbao) 元宝 ingots").font(.headline).foregroundStyle(Theme.ochre)
                        .accessibilityIdentifier("shrine.purse")
                }
                pilgrim(s)
                ForEach(slots(s), id: \.self) { slot in
                    Section(s.items.first { $0.slot == slot }?.slotName ?? slot) {
                        ForEach(s.items.filter { $0.slot == slot }) { item($0) }
                    }
                }
            } else if let failed {
                Text(failed).foregroundStyle(Theme.cinnabar)
                    .accessibilityIdentifier("shrine.failed")
            } else {
                ProgressView()
            }
        }
        .safeAreaInset(edge: .bottom) {
            // A purchase that fails shows here, over the open shelf.
            if shelf != nil, let failed {
                Text(failed).font(.callout).foregroundStyle(Theme.cinnabar)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding()
                    .background(.bar)
                    .accessibilityIdentifier("shrine.failed")
            } else if let note = shelf?.note {
                Text(note).font(.callout).foregroundStyle(shelf?.noteErr == true ? Theme.cinnabar : Theme.jade)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding()
                    .background(.bar)
                    .accessibilityIdentifier("shrine.note")
            }
        }
        .navigationTitle("土地庙 Shrine")
        .task { await load("Couldn't open the shrine") { try await engine.shrine() } }
    }

    private func slots(_ s: ShrineShelf) -> [String] {
        var seen: [String] = []
        for i in s.items where !seen.contains(i.slot) { seen.append(i.slot) }
        return seen
    }

    private func pilgrim(_ s: ShrineShelf) -> some View {
        Section("Your pilgrim") {
            VStack(alignment: .leading, spacing: 4) {
                Text("\(s.pilgrim.title) \(s.pilgrim.titleEnglish)").font(Theme.heading(18))
                Text("HP \(s.pilgrim.hp) · +\(s.pilgrim.damage) damage per hit").font(.subheadline.monospacedDigit())
                    .accessibilityIdentifier("shrine.sheet")
                ForEach(s.pilgrim.worn, id: \.slotName) { w in
                    LabeledContent(w.slotName, value: w.name.map { "\($0) \(w.english ?? "")" } ?? "—").font(.footnote)
                }
                ForEach(s.pilgrim.effects, id: \.self) { Text($0).font(.caption).foregroundStyle(.secondary) }
                Text("Materials: " + (s.materials.isEmpty ? "none yet: road wins that recall shaky words drop them" : s.materials.joined(separator: "  ")))
                    .font(.caption).foregroundStyle(.secondary)
            }
        }
    }

    private func item(_ g: ShrineShelf.Item) -> some View {
        Button {
            Task { await load("Couldn't buy or put on \(g.english)") { try await engine.shrineAct(g.id) } }
        } label: {
            HStack(alignment: .top) {
                VStack(alignment: .leading, spacing: 2) {
                    Glossed(chinese: g.name, pinyin: g.pinyin, english: g.english, size: 18)
                    Text(g.desc).font(.caption).foregroundStyle(.secondary)
                    if let r = g.recipe { Text("Craft from: \(r)").font(.caption2).foregroundStyle(.secondary) }
                }
                Spacer()
                Text(status(g)).font(.caption.bold()).foregroundStyle(tint(g))
            }
            .opacity(g.state == "later" ? 0.5 : 1)
        }
        .buttonStyle(.plain)
        .accessibilityIdentifier("shrine.item.\(g.id)")
    }

    private func status(_ g: ShrineShelf.Item) -> String {
        switch g.state {
        case "worn": "worn"
        case "owned": "owned"
        case "later": "after \(g.opens ?? 0)"
        case "craft": "craft"
        default: g.price ?? ""
        }
    }

    private func tint(_ g: ShrineShelf.Item) -> Color {
        switch g.state {
        case "worn", "craft": Theme.jade
        case "sale": Theme.ochre
        default: .secondary
        }
    }

    private func load(_ what: String, _ get: () async throws -> ShrineShelf) async {
        do {
            let s = try await get()
            if s.coins == true { Cue.coins.play() }
            shelf = s
            failed = nil
        } catch {
            failed = "\(what): \(error.localizedDescription)"
        }
    }
}
