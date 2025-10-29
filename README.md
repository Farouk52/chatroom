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

---

## 🧰 Requirements
- **Go 1.19+**
- Internet connection (for GitHub push)
- RPC communication enabled (default port `:1234`)

---

## 📦 GitHub Submission

Please submit a link to your **[GitHub repository](https://github.com/Farouk52/chatroom.git)** that includes:
- `server.go`
- `client.go`
- `README.md`
- A link to your **[recording (Running Project.mp4)](https://drive.google.com/drive/u/1/folders/1Q0LCS7PXsg7d880BKzn_Aol0HOL_kCsx)** inside this README file.

---

## 🎥 Demo Video
[▶️ Watch Demo Video on Google Drive](https://drive.google.com/drive/u/1/folders/1Q0LCS7PXsg7d880BKzn_Aol0HOL_kCsx)

---

## 👨‍💻 Author
**Farouk Alghannam**  
