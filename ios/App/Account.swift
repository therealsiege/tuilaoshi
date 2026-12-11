import AuthenticationServices
import Security
import SwiftUI
import TuiLaoShiCore

/// The learner's account with the game's server: signed in with Apple,
/// the session token kept in the Keychain. Sync, pairing the Mac and the
/// Claude features go through it.
@MainActor @Observable
final class Account {
    /// The server, from the app's Info.plist (TLSServer); empty until it is
    /// deployed. A Debug build's UI tests may point it at a stub server.
    nonisolated static let server = testArgument("-stub-server")
        ?? (Bundle.main.object(forInfoDictionaryKey: "TLSServer") as? String ?? "").trimmingCharacters(in: .whitespaces)

    /// The value after a UI test's launch argument, in Debug builds only:
    /// a release build never takes its server or token from the command line.
    nonisolated static func testArgument(_ name: String) -> String? {
        #if DEBUG
        let args = ProcessInfo.processInfo.arguments
        if let i = args.firstIndex(of: name), i + 1 < args.count { return args[i + 1] }
        #endif
        return nil
    }

    /// Deletes the account on a server, given the server and the token.
    typealias Remover = @Sendable (_ server: String, _ token: String) async throws -> Void

    private(set) var token: String?
    /// Asks a server for a pairing code, given the server and the token.
    typealias Pairer = @Sendable (_ server: String, _ token: String) async throws -> String

    var error: String?
    /// True once the account was deleted from this iPhone, until the next sign-in.
    private(set) var deleted = false
    private(set) var deleting = false
    private let remove: Remover
    private let pair: Pairer
    private(set) var pairing = false

    var signedIn: Bool { token != nil }

    /// Any Apple account may sign in, sync and pair a Mac; the Claude
    /// features are for invited accounts. Whether this one is, as the
    /// server said at sign-in; nil when it hasn't said (an older sign-in).
    private(set) var claudeInvited: Bool? {
        didSet { UserDefaults.standard.set(claudeInvited, forKey: Self.invitedKey) }
    }
    nonisolated static let invitedKey = "account.claudeInvited"
    /// What the app says when Claude is refused to an account not invited.
    nonisolated static let notInvited = "Claude features are for invited accounts."

    /// Whether the learner lets Claude read what they write (ClaudeConsent);
    /// signing out or deleting the account takes it back.
    var claudeAgreed: Bool {
        didSet { UserDefaults.standard.set(claudeAgreed, forKey: ClaudeConsent.key) }
    }

    /// This device's session token, or nil when signed out. Under -signed-out
    /// (UI tests) it is nil whatever the Keychain holds, here and everywhere a
    /// session is used: Engine.session, sync, the course and the mock test.
    nonisolated static func storedToken(
        arguments: [String] = ProcessInfo.processInfo.arguments, read: () -> String? = Keychain.read
    ) -> String? {
        arguments.contains("-signed-out") ? nil : read()
    }

    /// Tests pass a remover and a pairer that don't call the server.
    init(remove: @escaping Remover = Account.removeOnServer, pair: @escaping Pairer = Account.pairOnServer) {
        token = Self.storedToken()
        claudeAgreed = ClaudeConsent.given
        claudeInvited = UserDefaults.standard.object(forKey: Self.invitedKey) as? Bool
        self.remove = remove
        self.pair = pair
    }

    nonisolated static let pairOnServer: Pairer = { server, token in
        try await Task.detached { () throws -> String in
            var e: NSError?
            let code = MobilePairingCode(server, token, &e)
            if let e { throw e }
            return code
        }.value
    }

    nonisolated static let removeOnServer: Remover = { server, token in
        try await Task.detached {
            var e: NSError?
            _ = MobileDeleteAccount(server, token, &e)
            if let e { throw e }
        }.value
    }

    /// Trades Sign in with Apple's identity token for the server's session.
    func signIn(with result: Result<ASAuthorization, any Error>) async {
        error = nil
        guard !Self.server.isEmpty else {
            error = "The game's server isn't set up yet."
            return
        }
        switch result {
        case .failure(let e):
            if (e as? ASAuthorizationError)?.code != .canceled { error = e.localizedDescription }
        case .success(let auth):
            guard let cred = auth.credential as? ASAuthorizationAppleIDCredential,
                  let data = cred.identityToken, let identity = String(data: data, encoding: .utf8) else {
                error = "Apple didn't return an identity token."
                return
            }
            do {
                let server = Self.server
                let json = try await Task.detached { () throws -> String in
                    var e: NSError?
                    let s = MobileSignInWithApple(server, identity, Engine.syncName, &e)
                    if let e { throw e }
                    return s
                }.value
                try adopt(session: json)
            } catch {
                self.error = error.localizedDescription
            }
        }
    }

    /// Keeps the session the server gave on sign-in: the token, and whether
    /// the account is invited to the Claude features.
    func adopt(session json: String) throws {
        struct Session: Decodable { let token: String; let claude: Bool? }
        let s = try JSONDecoder().decode(Session.self, from: Data(json.utf8))
        Keychain.save(s.token)
        token = s.token
        claudeInvited = s.claude
        deleted = false
    }

    func signOut() {
        Keychain.delete()
        token = nil
        claudeInvited = nil
        claudeAgreed = false
    }

    /// Deletes the account and the progress synced to the server, for every
    /// device, then forgets the token here. Progress on this iPhone stays.
    func deleteAccount() async {
        guard let token, !deleting else { return }
        error = nil
        deleting = true
        defer { deleting = false }
        do {
            try await remove(Self.server, token)
            Keychain.delete()
            self.token = nil
            claudeInvited = nil
            claudeAgreed = false
            deleted = true
        } catch {
            self.error = "Couldn't delete the account: \(error.localizedDescription)"
        }
    }

    /// A code the Mac claims with `tuilaoshi -pair CODE`, or nil with the
    /// reason in error. One is asked for at a time.
    func pairingCode() async -> String? {
        guard let token, !pairing else { return nil }
        error = nil
        pairing = true
        defer { pairing = false }
        do {
            return try await pair(Self.server, token)
        } catch {
            self.error = "Couldn't get a pairing code: \(error.localizedDescription)"
            return nil
        }
    }
}

/// The session token in the Keychain, this device only.
enum Keychain {
    nonisolated(unsafe) private static let query: [String: Any] = [
        kSecClass as String: kSecClassGenericPassword,
        kSecAttrService as String: "com.therealsiege.tuilaoshi.session",
        kSecAttrAccount as String: "server",
    ]

    static func read() -> String? {
        if let token = Account.testArgument("-test-token") { return token } // UI tests, Debug only
        var q = query
        q[kSecReturnData as String] = true
        var out: AnyObject?
        guard SecItemCopyMatching(q as CFDictionary, &out) == errSecSuccess, let data = out as? Data else { return nil }
        return String(data: data, encoding: .utf8)
    }

    static func save(_ token: String) {
        delete()
        var q = query
        q[kSecValueData as String] = Data(token.utf8)
        q[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
        SecItemAdd(q as CFDictionary, nil)
    }

    static func delete() { SecItemDelete(query as CFDictionary) }
}

/// Signing in, pairing the Mac, and deleting the account, in Settings.
struct AccountSection: View {
    @Environment(Account.self) private var account
    @Environment(Engine.self) private var engine
    @State private var code: String?
    @State private var confirmDelete = false

    var body: some View {
        Section("Account and sync") {
            if Account.server.isEmpty {
                Text("Sync and Claude come with the game's server, which isn't set up yet. Progress is kept on this iPhone.")
                    .font(.footnote).foregroundStyle(.secondary)
            } else if account.signedIn {
                Label("Signed in", systemImage: "checkmark.seal")
                if account.claudeInvited == false {
                    Text("\(Account.notInvited) Sync and pairing a Mac work for every account.")
                        .font(.footnote).foregroundStyle(.secondary)
                } else {
                    Toggle("Let Claude read what you write", isOn: Binding(get: { account.claudeAgreed }, set: { account.claudeAgreed = $0 }))
                        .accessibilityIdentifier("claude.agree")
                    Text(ClaudeConsent.ask).font(.footnote).foregroundStyle(.secondary)
                }
                Button("Sync now") { Task { await engine.syncNow() } }
                Button("Pair a Mac") {
                    Task {
                        // A failure keeps the last code, which may still work.
                        if let new = await account.pairingCode() { code = new }
                    }
                }
                .disabled(account.pairing)
                if let code {
                    Text("On the Mac, run:  tuilaoshi -pair \(code)").font(.callout.monospaced()).textSelection(.enabled)
                    Text("The code works once, for 10 minutes.").font(.caption).foregroundStyle(.secondary)
                }
                Button("Download the course") { Task { await engine.downloadContent() } }
                    .disabled(engine.content.isDownloading)
                ContentStatus()
                Button("Sign out", role: .destructive) {
                    account.signOut()
                    Task { await engine.downloadContent() } // says it is signed out
                }
                Button("Delete account", role: .destructive) { confirmDelete = true }
                    .disabled(account.deleting)
                    .confirmationDialog("Delete your account?", isPresented: $confirmDelete, titleVisibility: .visible) {
                        Button("Delete account", role: .destructive) {
                            Task {
                                await account.deleteAccount()
                                code = nil
                                await engine.syncNow()
                            }
                        }
                        Button("Cancel", role: .cancel) {}
                    } message: {
                        Text("This deletes your account and the progress synced to the server, for every device, and can't be undone. The progress on this iPhone stays.")
                    }
            } else {
                if account.deleted {
                    Label("Account deleted", systemImage: "trash")
                    Text("Your account and the progress synced to the server are gone. The progress on this iPhone stays; sign in again to start a new account.")
                        .font(.footnote).foregroundStyle(.secondary)
                }
                SignInWithAppleButton(.signIn) { $0.requestedScopes = [.email] } onCompletion: { result in
                    Task {
                        await account.signIn(with: result)
                        await engine.syncNow()
                        await engine.downloadContent()
                    }
                }
                .frame(height: 44)
                ContentStatus()
            }
            if let policy = URL(string: "https://tuilaoshi.vercel.app/privacy") {
                Link("Privacy policy", destination: policy).accessibilityIdentifier("settings.privacy")
            }
            if let e = account.error { Text(e).font(.footnote).foregroundStyle(Theme.cinnabar) }
        }
    }
}
