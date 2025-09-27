# Go-React Real-Time Chat Application

This is a simple real-time chat application built with a Go backend and a React frontend. Communication between the client and server is handled using WebSockets.

## Technology Stack

- **Backend**: Go with the `gorilla/websocket` library.
- **Frontend**: React (`create-react-app`).

## Prerequisites

- [Go](https://golang.org/doc/install) (version 1.15 or higher)
- [Node.js and npm](https://nodejs.org/en/download/) (version 14 or higher)

## Installation and Execution

Follow these steps to get the application running on your local machine.

### 1. Build the Frontend

First, you need to install the dependencies for the React client and then build the static files.

```bash
# Navigate to the client directory
cd client

# Install dependencies
# If you encounter issues, try removing node_modules and package-lock.json first
npm install

# Build the application for production
npm run build
```

This will create a `build` directory inside the `client` folder. The Go server is configured to serve the files from this directory.

### 2. Run the Backend Server

Next, navigate to the `server` directory and run the Go application.

```bash
# Navigate to the server directory from the root
cd server

# Run the server
go run main.go
```

The server will start and you will see the following message in your terminal:
`http server started on :8080`

### 3. Access the Application

Now that the server is running, open your web browser and navigate to:

[http://localhost:8080](http://localhost:8080)

You should see the chat application. Enter a username, and you can start sending messages in real-time.