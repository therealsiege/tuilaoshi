import Foundation
import Network

/// A stand-in for the game's server's POST /api/claude on localhost: it
/// streams Claude's events for a fixed reply, as the server does, or
/// refuses with a status, and keeps the request bodies it was sent. The
/// unit tests call the engine with its URL; the UI tests launch the app
/// pointed at it (-stub-server, -test-token, Debug builds only).
final class StubServer: @unchecked Sendable {
    private let listener: NWListener
    private let queue = DispatchQueue(label: "stub-server")
    private let lock = NSLock()
    private var _bodies: [String] = []
    private let reply: String
    private let status: Int

    var bodies: [String] { lock.withLock { _bodies } }
    private(set) var url = ""

    init(reply: String, status: Int = 200) throws {
        self.reply = reply
        self.status = status
        listener = try NWListener(using: .tcp, on: .any)
        let ready = DispatchSemaphore(value: 0)
        listener.stateUpdateHandler = { if case .ready = $0 { ready.signal() } }
        listener.newConnectionHandler = { [weak self] conn in self?.serve(conn) }
        listener.start(queue: queue)
        guard ready.wait(timeout: .now() + 10) == .success, let port = listener.port else {
            throw CocoaError(.featureUnsupported)
        }
        url = "http://127.0.0.1:\(port.rawValue)"
    }

    deinit { listener.cancel() }

    private func serve(_ conn: NWConnection) {
        conn.start(queue: queue)
        read(conn, Data())
    }

    /// Reads a whole request (headers, then Content-Length bytes), then answers.
    private func read(_ conn: NWConnection, _ got: Data) {
        conn.receive(minimumIncompleteLength: 1, maximumLength: 1 << 16) { [weak self] data, _, done, _ in
            guard let self else { return }
            var all = got
            if let data { all.append(data) }
            let text = String(decoding: all, as: UTF8.self)
            if let split = text.range(of: "\r\n\r\n") {
                let head = text[..<split.lowerBound].lowercased()
                let length = head.split(separator: "\r\n").first { $0.hasPrefix("content-length:") }
                    .flatMap { Int($0.dropFirst("content-length:".count).trimmingCharacters(in: .whitespaces)) } ?? 0
                let body = text[split.upperBound...]
                if body.utf8.count >= length {
                    self.lock.withLock { self._bodies.append(String(body)) }
                    self.answer(conn)
                    return
                }
            }
            if done { conn.cancel() } else { self.read(conn, all) }
        }
    }

    private func answer(_ conn: NWConnection) {
        var out: String
        if status != 200 {
            let body = #"{"error":"daily Claude limit reached: 30 calls a day; it resets at midnight UTC"}"#
            out = "HTTP/1.1 \(status) Refused\r\nContent-Type: application/json\r\nContent-Length: \(body.utf8.count)\r\nConnection: close\r\n\r\n" + body
        } else {
            let text = String(decoding: try! JSONEncoder().encode(reply), as: UTF8.self)
            let events = [
                ("message_start", #"{"type":"message_start","message":{"id":"msg_stub","type":"message","role":"assistant","model":"claude-stub","content":[],"stop_reason":null,"usage":{"input_tokens":5,"output_tokens":1}}}"#),
                ("content_block_start", #"{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}"#),
                ("content_block_delta", #"{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"# + text + "}}"),
                ("content_block_stop", #"{"type":"content_block_stop","index":0}"#),
                ("message_delta", #"{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":9}}"#),
                ("message_stop", #"{"type":"message_stop"}"#),
            ]
            out = "HTTP/1.1 200 OK\r\nContent-Type: text/event-stream; charset=utf-8\r\nConnection: close\r\n\r\n"
            for (type, data) in events { out += "event: \(type)\ndata: \(data)\n\n" }
        }
        conn.send(content: Data(out.utf8), contentContext: .finalMessage, isComplete: true, completion: .contentProcessed { _ in conn.cancel() })
    }
}
