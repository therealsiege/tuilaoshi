import SwiftUI
import TuiLaoShiCore

/// What Look up found, as the engine's LookUp() reports it.
struct LookupResults: Decodable, Equatable, Sendable {
    struct Hit: Decodable, Equatable, Hashable, Sendable {
        let path: String
        let title: String
        let icon: String
        let level: String
        let pinyin: String?
        let meaning: String?
        /// The row of the page's word list that matched.
        let word: String?
    }
    let total: Int
    let pages: [Hit]
}

/// A wiki page laid out for reading, as the engine's WikiPage() gives it.
struct WikiPage: Decodable, Sendable {
    struct Link: Decodable, Hashable, Sendable {
        let path: String
        let title: String
    }
    struct Block: Decodable, Sendable {
        let kind: String
        let level: Int?
        let tokens: [Reading.Token]
        let links: [Link]?
    }
    let path: String
    let title: String
    let type: String
    let level: String
    let blocks: [Block]
}

/// A page to open from Look up.
struct PageRef: Hashable {
    let path: String
}

extension Engine {
    func lookUp(_ query: String) async throws -> LookupResults {
        try await decode(LookupResults.self) { h, e in h.core.lookUp(query, error: e) }
    }

    func wikiPage(_ path: String) async throws -> WikiPage {
        try await decode(WikiPage.self) { h, e in h.core.wikiPage(path, error: e) }
    }
}

/// Look up (查): search the wiki's grammar, vocabulary and character pages
/// by Chinese, pinyin with or without tones, or English, as the Mac's
/// browser does, and read a page with pinyin over its Chinese.
struct LookupView: View {
    var query = ""
    @Environment(Engine.self) private var engine
    @State private var text = ""
    @State private var results: LookupResults?
    @State private var error: String?

    var body: some View {
        List {
            if let results {
                if results.total > results.pages.count {
                    Text("The first \(results.pages.count) of \(results.total) pages").font(.caption).foregroundStyle(.secondary)
                }
                ForEach(results.pages, id: \.self) { hit in
                    NavigationLink(value: PageRef(path: hit.path)) { row(hit) }
                        .accessibilityIdentifier("lookup.hit")
                }
            }
            if let error { Text(error).foregroundStyle(Theme.cinnabar) }
        }
        .overlay {
            if text.trimmingCharacters(in: .whitespaces).isEmpty {
                ContentUnavailableView("查 Look up", systemImage: "magnifyingglass",
                                       description: Text("Type Chinese, pinyin (tones optional: shu, shū or shu1) or English."))
            } else if results?.total == 0 {
                ContentUnavailableView.search(text: text)
            }
        }
        .searchable(text: $text, placement: .navigationBarDrawer(displayMode: .always), prompt: "书, shu, book")
        .textInputAutocapitalization(.never)
        .autocorrectionDisabled()
        .navigationTitle("查 Look up")
        .onAppear { if text.isEmpty { text = query } }
        .task(id: text) { await search(text) }
    }

    private func row(_ hit: LookupResults.Hit) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 10) {
            Text(hit.icon).font(.headline).foregroundStyle(Theme.jade)
            VStack(alignment: .leading, spacing: 2) {
                Text(hit.title).font(.headline)
                if let p = hit.pinyin, !p.isEmpty { Pinyin.coloured(p).font(.subheadline) }
                if let w = hit.word { Text(w).font(.caption).foregroundStyle(.secondary) }
            }
            Spacer()
            Text(hit.level).font(.caption).foregroundStyle(.secondary)
        }
    }

    private func search(_ q: String) async {
        guard !q.trimmingCharacters(in: .whitespaces).isEmpty else { results = nil; return }
        try? await Task.sleep(for: .milliseconds(200)) // wait for the typing to pause
        guard !Task.isCancelled else { return }
        do {
            results = try await engine.lookUp(q)
            error = nil
        } catch { self.error = error.localizedDescription }
    }
}

/// A wiki page: headings, text, examples and word tables, each Chinese
/// word with its pinyin over it and a tap for its gloss, and the pages it
/// links to.
struct WikiPageView: View {
    let path: String
    @Environment(Engine.self) private var engine
    @State private var page: WikiPage?
    @State private var picked: Reading.Token?
    @State private var error: String?

    var body: some View {
        VStack(spacing: 0) {
            ScrollView {
                VStack(alignment: .leading, spacing: 12) {
                    if let page {
                        Text([page.type, page.level].filter { !$0.isEmpty }.joined(separator: " · "))
                            .font(.caption).foregroundStyle(.secondary)
                        ForEach(page.blocks.indices, id: \.self) { block(page.blocks[$0]) }
                    } else if let error {
                        Text(error).foregroundStyle(Theme.cinnabar)
                    } else {
                        ProgressView()
                    }
                }
                .padding()
                .frame(maxWidth: .infinity, alignment: .leading)
            }
            if let picked { gloss(picked) }
        }
        .navigationTitle(page?.title ?? "")
        .navigationBarTitleDisplayMode(.inline)
        .task {
            do { page = try await engine.wikiPage(path) } catch { self.error = error.localizedDescription }
        }
    }

    @ViewBuilder
    private func block(_ b: WikiPage.Block) -> some View {
        switch b.kind {
        case "heading":
            line(b.tokens, size: b.level == 1 ? 26 : 20, bold: true)
                .padding(.top, b.level == 1 ? 0 : 8)
        case "item":
            HStack(alignment: .firstTextBaseline, spacing: 6) {
                Text("•").foregroundStyle(Theme.ochre)
                line(b.tokens, size: 18)
            }
            links(b.links)
        case "header", "row":
            line(b.tokens, size: 18, bold: b.kind == "header")
                .padding(.vertical, 2)
                .frame(maxWidth: .infinity, alignment: .leading)
                .overlay(alignment: .bottom) { Divider() }
            links(b.links)
        default:
            line(b.tokens, size: 17)
            links(b.links)
        }
    }

    /// Words with pinyin over the Chinese; English flows a word at a time.
    private func line(_ tokens: [Reading.Token], size: CGFloat, bold: Bool = false) -> some View {
        FlowLayout(spacing: 0, lineSpacing: 4) {
            ForEach(Array(tokens.enumerated()), id: \.offset) { _, tok in
                VStack(spacing: 0) {
                    if tok.word, let p = tok.pinyin { Pinyin.coloured(p).font(.system(size: size * 0.6)).lineLimit(1).fixedSize() } else { Text(" ").font(.system(size: size * 0.6)) }
                    Text(tok.text).font(.system(size: size, weight: bold ? .semibold : .regular))
                        .background(picked == tok ? Theme.ochre.opacity(0.35) : .clear, in: .rect(cornerRadius: 3))
                }
                .onTapGesture { if tok.word { picked = picked == tok ? nil : tok } }
            }
        }
    }

    @ViewBuilder
    private func links(_ links: [WikiPage.Link]?) -> some View {
        if let links, !links.isEmpty {
            ForEach(links, id: \.self) { l in
                NavigationLink(value: PageRef(path: l.path)) { Label(l.title, systemImage: "arrow.turn.down.right").font(.footnote) }
            }
        }
    }

    private func gloss(_ tok: Reading.Token) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack(alignment: .firstTextBaseline) {
                Text(tok.text).font(.system(size: 30))
                if let p = tok.pinyin { Pinyin.coloured(p).font(.title3.italic()) }
                Spacer()
                Button { Speaker.chinese(tok.text) } label: { Image(systemName: "speaker.wave.2") }
                    .accessibilityLabel("Read the word aloud")
                NavigationLink(value: LookupQuery(text: tok.text)) { Text("More") }
                    .accessibilityIdentifier("gloss.more")
            }
            Text(tok.english ?? "Not in your decks yet.").foregroundStyle(tok.english == nil ? .secondary : .primary)
        }
        .padding()
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(.background.secondary)
    }
}

/// A word to look up, from a gloss's More.
struct LookupQuery: Hashable {
    let text: String
}

extension View {
    /// Look up for a word (a gloss's More) and the pages it opens, from
    /// anywhere in camp's navigation.
    func lookupDestinations() -> some View {
        navigationDestination(for: LookupQuery.self) { LookupView(query: $0.text) }
            .navigationDestination(for: PageRef.self) { WikiPageView(path: $0.path) }
    }
}
