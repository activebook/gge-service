# GGE Service (Golang Gen and Embedding Service)

A powerful AI-powered knowledge management service built with Go that provides embeddings, text generation, and semantic search capabilities.

## 🚀 Features

- **RESTful API**: Complete REST API for managing notes and configurations
- **Vector Search**: Semantic search using embeddings (Milvus Lite)
- **AI Integration**: Support for OpenAI and Google GenAI APIs
- **Real-time Updates**: Server-Sent Events (SSE) for streaming AI generation
- **Flexible Storage**: JSON-based content storage with BadgerDB
- **Configurable Logging**: Multiple log levels with file output
- **Cross-platform**: Proper OS-specific configuration directories

## 📋 Prerequisites

- Go 1.21 or higher
- Node.js (for running API tests)

## 🛠️ Installation & Setup

1. **Clone and build the project:**
   ```bash
   git clone <repository-url>
   cd gge-service
   go mod tidy
   go build -o gge cmd/gge/main.go
   ```

2. **Run the service:**
   ```bash
   ./gge
   ```
   The service will start on `http://localhost:7777` and create configuration files in the appropriate system directory.

3. **Test the API:**
   ```bash
   node test-api.js
   ```

## 📖 API Endpoints

### Health Check
- `GET /health` - Check service health

### Configuration
- `POST /api/v1/config/gen` - Update generation AI config
- `POST /api/v1/config/tool` - Update tool AI config
- `POST /api/v1/config/embed` - Update embedding AI config

### Notes Management
- `POST /api/v1/notes` - Create/update a note
- `GET /api/v1/notes?title=<title>` - Get a specific note
- `DELETE /api/v1/notes` - Delete a note
- `GET /api/v1/notes/titles?offset=0&limit=10` - List notes with pagination

### Search
- `GET /api/v1/search?query=<query>&limit=10` - Search by title
- `GET /api/v1/search/semantic?query=<query>&offset=0&limit=10` - Semantic search
- `GET /api/v1/search/category?key=<key>&query=<query>&offset=0&limit=10` - Search by content key

### Real-time (SSE)
- `GET /api/v1/sse/gen?prompt=<prompt>` - Stream content generation
- `GET /api/v1/sse/tool?prompt=<prompt>` - Stream tool usage
- `GET /api/v1/sse/embed?prompt=<prompt>` - Stream embedding generation

## ⚙️ Configuration

The service automatically creates a configuration file in the appropriate system directory:

- **macOS**: `~/Library/Application Support/GGE/gge.yaml`
- **Linux**: `~/.config/GGE/gge.yaml`
- **Windows**: `%APPDATA%/GGE/gge.yaml`

### Configuration Structure

```yaml
server:
  endpoint: "localhost"
  port: 7777
log:
  file: "gge.log"
  level: "info"
agents:
  gen:
    key: ""
    model: "gpt-3.5-turbo"
    system: "You are a helpful assistant."
    base-url: "https://api.openai.com/v1"
    provider: "openai"
  tool:
    key: ""
    model: "gpt-3.5-turbo"
    template: "You are a helpful assistant."
    base-url: "https://api.openai.com/v1"
    provider: "openai"
    tool: ""
  embedding:
    key: ""
    model: "text-embedding-3-small"
    base-url: "https://api.openai.com/v1"
    provider: "openai"
    vector-size: 1536
```

## 🧪 Testing

### Using the JavaScript Test Script

The `test-api.js` script provides comprehensive testing of all API endpoints:

```bash
node test-api.js
```

### Manual Testing with curl

```bash
# Health check
curl http://localhost:7777/health

# Create a note
curl -X POST http://localhost:7777/api/v1/notes \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My Note",
    "content": {
      "summary": {"text": "Note summary", "embedding": true},
      "tags": {"text": "tag1,tag2", "embedding": true}
    }
  }'

# Search notes
curl "http://localhost:7777/api/v1/search?query=test&limit=10"
```

## 📁 Project Structure

```
├── cmd/gge/           # Main application entry point
├── internal/
│   ├── config/        # Configuration management
│   ├── models/        # Data models (TODO)
│   ├── storage/       # Database operations (TODO)
│   ├── ai/           # AI service integrations (TODO)
│   ├── api/          # HTTP handlers (TODO)
│   ├── search/       # Search implementations (TODO)
│   └── sse/          # Server-sent events (TODO)
├── pkg/
│   ├── logger/       # Logging utilities
│   └── utils/        # Common utilities (TODO)
├── test-api.js       # API testing script
└── design.md         # Project design document
```

## 🔄 Development Status

### ✅ Completed (Phase 1)
- [x] Go project structure and module setup
- [x] Configuration management with Viper
- [x] Logging system with configurable levels
- [x] Basic REST API framework with Gin
- [x] CORS middleware and error handling
- [x] OS-specific configuration directories
- [x] API test script in JavaScript

### 🚧 In Progress (Phase 2+)
- [ ] Database integration (BadgerDB + Milvus Lite)
- [ ] AI service clients (OpenAI, Google GenAI)
- [ ] Note CRUD operations
- [ ] Search implementations
- [ ] Real-time SSE endpoints
- [ ] Comprehensive testing

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- Built with [Gin](https://gin-gonic.com/) web framework
- Uses [Viper](https://github.com/spf13/viper) for configuration
- Vector search powered by [Milvus Lite](https://milvus.io/)
- Persistent storage with [BadgerDB](https://dgraph.io/badger)