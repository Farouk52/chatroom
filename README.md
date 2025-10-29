# 🗨️ Simple Chatroom using RPC

This project implements a simple chatroom using **Remote Procedure Call (RPC)** in Go.  
It allows multiple clients to connect to a coordinating server, send messages, and fetch the full chat history.

---

## 🧠 Project Description

The system consists of two parts:

### 🖥️ Server
- Receives messages from clients via RPC calls.
- Stores all messages in a list (chat history).
- Returns the full chat history to any client that sends a message.

### 💬 Client
- Connects to the server using RPC.
- Asks the user for their **name**.
- Sends messages to the server and displays the updated chat history.
- Runs continuously until the user types **`exit`**.
- Displays a goodbye message when exiting.

---

## 🧩 Files Included

| File | Description |
|------|--------------|
| `server.go` | RPC chat server implementation |
| `client.go` | Client-side chatroom interface |

---

## ⚙️ How to Run

1. **Run the Server**
   ```bash
   go run server.go
   ```
   Output:
   ```
   Chat server is running on port 1234...
   ```

2. **Run the Client**
   ```bash
   go run client.go
   ```
   Example:
   ```
   Enter your name: One
   Welcome One! You've joined the chat. Type a message to see the chat history.
   ```

3. **Chat Example**
   ```
   Enter message (or 'exit' to quit): Hi

   --- Chat History ---
   One: Hi
   --------------------

   Enter message (or 'exit' to quit): exit

   Goodbye One! 👋
   Thanks for using the chatroom.
   ```

## 🎥 Demo Video
[▶️ Watch Demo Video on Google Drive](https://drive.google.com/file/d/1uv0In-UE0wC-i4BEUrlt--TvHy9NQsce/view?usp=sharing)

---

## 👨‍💻 Author
**Farouk Alghannam**  
