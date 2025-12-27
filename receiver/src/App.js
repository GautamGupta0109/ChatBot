import React, { useEffect, useState } from "react";

function App() {
  const [messages, setMessages] = useState([]);
  const [input, setInput] = useState("");
  const ws = React.useRef(null);

  useEffect(() => {
    ws.current = new WebSocket("ws://localhost:8081/ws");

    ws.current.onmessage = (event) => {
      setMessages((prev) => [...prev, { text: event.data, fromMe: false }]);
    };

    return () => ws.current.close();
  }, []);

  const sendMessage = () => {
    if (!input) return;

    ws.current.send(input);

    // Add only once locally
    setMessages((prev) => [...prev, { text: input, fromMe: true }]);

    setInput("");
  };

  return (
    <div style={{ padding: 20 }}>
      <h2>Receiver</h2>

      <div style={{ height: 400, overflowY: "auto", border: "1px solid #aaa", padding: 10 }}>
        {messages.map((m, i) => (
          <div key={i} style={{ textAlign: m.fromMe ? "right" : "left" }}>
            <span style={{
              padding: "8px 12px",
              background: m.fromMe ? "#c8f7c5" : "#eee",
              borderRadius: 10,
              display: "inline-block",
              marginBottom: 8
            }}>
              {m.text}
            </span>
          </div>
        ))}
      </div>

      <input value={input} onChange={e => setInput(e.target.value)} style={{ width: "80%", padding: 10 }} />
      <button onClick={sendMessage} style={{ padding: 10 }}>Send</button>
    </div>
  );
}

export default App;
