import XCTest
@testable import TuiLaoShi

/// Deleting the account, with the server call stubbed: a real one needs a
/// real Sign in with Apple.
@MainActor
final class AccountTests: XCTestCase {
    private var saved: String?
    private var savedInvited: Any?

    override func setUp() async throws {
        saved = Keychain.read()
        savedInvited = UserDefaults.standard.object(forKey: Account.invitedKey)
        Keychain.save("token-before")
    }

    override func tearDown() async throws {
        if let saved { Keychain.save(saved) } else { Keychain.delete() }
        UserDefaults.standard.set(savedInvited, forKey: Account.invitedKey)
    }

    /// -signed-out hides the stored token from the account and from the
    /// session the engine is handed alike.
    func testSignedOutHidesTheStoredToken() {
        XCTAssertNil(Account.storedToken(arguments: ["-signed-out"], read: { "tok" }))
        XCTAssertEqual(Account.storedToken(arguments: [], read: { "tok" }), "tok")
        XCTAssertNil(Account.storedToken(arguments: [], read: { nil }))
    }

    func testDeletingForgetsTheTokenAndSaysSo() async throws {
        let calls = Calls()
        let account = Account { server, token in await calls.add("\(server) \(token)") }
        XCTAssertTrue(account.signedIn)

        await account.deleteAccount()

        let seen = await calls.all
        XCTAssertEqual(seen, ["\(Account.server) token-before"])
        XCTAssertFalse(account.signedIn)
        XCTAssertTrue(account.deleted)
        XCTAssertNil(account.error)
        XCTAssertNil(Keychain.read(), "the Keychain token should be gone")
    }

    func testASignInSaysWhetherClaudeIsInvited() async throws {
        let account = Account { _, _ in }
        try account.adopt(session: #"{"token":"token-open","device":"iphone","expiresAt":"2027-11-29T00:00:00Z","claude":false}"#)
        XCTAssertTrue(account.signedIn)
        XCTAssertEqual(account.claudeInvited, false)
        XCTAssertEqual(Keychain.read(), "token-open")
        XCTAssertEqual(Account().claudeInvited, false, "a relaunch should remember it")

        try account.adopt(session: #"{"token":"token-invited","claude":true}"#)
        XCTAssertEqual(account.claudeInvited, true)

        account.signOut()
        XCTAssertNil(account.claudeInvited)
        XCTAssertNil(Account().claudeInvited)
    }

    func testAFailedDeleteKeepsTheSignIn() async throws {
        struct Refused: LocalizedError { var errorDescription: String? { "server: try again" } }
        let account = Account { _, _ in throw Refused() }

        await account.deleteAccount()

        XCTAssertTrue(account.signedIn)
        XCTAssertFalse(account.deleted)
        XCTAssertEqual(account.error, "Couldn't delete the account: server: try again")
        XCTAssertEqual(Keychain.read(), "token-before")
    }

    func testAFailedPairingSaysWhyUntilOneWorks() async {
        struct Offline: LocalizedError { var errorDescription: String? { "offline" } }
        let failing = Account(pair: { _, _ in throw Offline() })
        let none = await failing.pairingCode()
        XCTAssertNil(none)
        XCTAssertEqual(failing.error, "Couldn't get a pairing code: offline")
        XCTAssertFalse(failing.pairing)

        let account = Account(pair: { _, token in "code for \(token)" })
        account.error = "Couldn't get a pairing code: offline"
        let code = await account.pairingCode()
        XCTAssertEqual(code, "code for token-before")
        XCTAssertNil(account.error)
    }
}

private actor Calls {
    var all: [String] = []
    func add(_ s: String) { all.append(s) }
}
