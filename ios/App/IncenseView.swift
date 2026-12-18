import SwiftUI

/// This week's rest day, as the engine's RestDay() reports it.
struct RestDay: Decodable, Equatable, Sendable {
    let today: Bool
    let taken: String?
}

extension Engine {
    func restDay() async throws -> RestDay { try await decode(RestDay.self) { h, e in h.core.restDay(e) } }
    func burnIncense() async throws -> RestDay { try await decode(RestDay.self) { h, e in h.core.burnIncense(e) } }
}

/// 烧香 A rest day: once a week the learner burns incense and rests, and
/// the streak holds. Today's is offered until the week's is taken.
struct IncenseRow: View {
    @Environment(Engine.self) private var engine
    @State private var rest: RestDay?
    @State private var note: String?

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            if let rest {
                if rest.today {
                    Label("Incense burns: today is your rest day. The streak holds.", systemImage: "flame")
                        .foregroundStyle(Theme.ochre)
                        .accessibilityIdentifier("incense.burning")
                } else if let taken = rest.taken {
                    Text("This week's rest day was \(taken). Another comes on Monday.")
                        .font(.footnote).foregroundStyle(.secondary)
                } else {
                    Button { Task { await burn() } } label: {
                        Label("烧香 Burn incense and rest today", systemImage: "flame")
                    }
                    .buttonStyle(.bordered)
                    .accessibilityIdentifier("incense.burn")
                    Text("Once a week, a day of rest keeps the streak.").font(.caption).foregroundStyle(.secondary)
                }
            }
            if let note { Text(note).font(.footnote).foregroundStyle(Theme.cinnabar) }
        }
        .task(id: engine.status) { rest = try? await engine.restDay() }
    }

    private func burn() async {
        do {
            rest = try await engine.burnIncense()
            note = nil
            await engine.refresh()
        } catch {
            note = error.localizedDescription
        }
    }
}
