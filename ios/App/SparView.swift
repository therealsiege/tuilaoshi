import SwiftUI

/// Sparring (成语接龙): who to duel with, reached from Talk. The duel is the
/// party screen's (IdiomDuelView), by the Mac's rules.
struct SparView: View {
    @Environment(Engine.self) private var engine
    @Environment(Account.self) private var account
    @State private var partners: [SparPartner] = []
    @State private var note: String?
    @State private var duelling: SparPartner?

    var body: some View {
        List {
            Section {
                Text("Your companion plays a four-character idiom; you answer with one that starts with its last character. 一心一意 → 意气风发.")
                    .font(.footnote).foregroundStyle(.secondary)
                if account.claude == nil {
                    Text(ClaudeTrouble.signedOut("Sparring with the party")).font(.footnote).foregroundStyle(.secondary)
                        .accessibilityIdentifier("spar.trouble")
                }
                if let note { Text(note).font(.footnote).foregroundStyle(Theme.cinnabar) }
            }
            Section("师徒 Who to spar with") {
                ForEach(partners, id: \.self) { p in
                    Button { duelling = p } label: {
                        VStack(alignment: .leading, spacing: 2) {
                            Text("\(p.name) \(p.english)").font(.headline)
                            if let why = p.why { Text(why).font(.caption).foregroundStyle(.secondary) }
                        }
                    }
                    .disabled(p.why != nil || account.claude == nil)
                }
            }
        }
        .navigationTitle("成语接龙 Spar")
        .fullScreenCover(item: $duelling) { p in
            NavigationStack { IdiomDuelView(name: p.name) }.environment(engine)
        }
        .task {
            do { partners = try await engine.sparPartners() } catch { note = error.localizedDescription }
        }
    }
}
