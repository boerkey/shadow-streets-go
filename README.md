# Shadow Streets - Go Backend

A comprehensive backend server for Shadow Streets, a multiplayer game built with Go and Gin framework. This backend handles game logic, user management, real-time features, and integrations with Firebase, OneSignal, and RevenueCat.

## 🚀 Features

- **RESTful API** - Complete REST API for game operations
- **Real-time Communication** - WebSocket support for live game updates
- **User Management** - Authentication, authorization, and user profiles
- **Game Systems** - Characters, gangs, properties, fights, quests, and more
- **Scheduled Tasks** - Cron jobs for automated game processes
- **Push Notifications** - OneSignal integration
- **In-App Purchases** - RevenueCat webhook integration
- **Email Services** - Email verification and password reset
- **Firebase Integration** - Real-time database and authentication

## 📋 Prerequisites

- **Go 1.20+** - [Download Go](https://golang.org/dl/)
- **MySQL 5.7+** - Database server
- **Firebase Project** - For real-time database and authentication
- **OneSignal Account** - For push notifications (optional)
- **RevenueCat Account** - For in-app purchases (optional)

## 🛠️ Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/boerkey/shadow-streets-go.git
   cd shadow-streets-go
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Set up environment variables**
   ```bash
   cp .env.example .env
   ```
   Edit `.env` and fill in all required values (see Configuration section below).

4. **Set up Firebase credentials**
   
   Option 1: Place your Firebase service account key at `keys/serviceAccountKey.json`
   
   Option 2: Set `FIREBASE_CREDENTIALS_JSON` environment variable with the full JSON content

5. **Run database migrations**
   ```bash
   go run main.go
   ```
   Migrations run automatically on startup.

## ⚙️ Configuration

Create a `.env` file based on `.env.example` with the following required variables:

### Required Environment Variables

| Variable | Description | Example |
|----------|-------------|---------|
| `APP_ENV` | Application environment | `development` or `production` |
| `PORT` | Server port | `8090` |
| `DB_CREDENTIALS` | MySQL connection string | `user:password@tcp(localhost:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local` |
| `FIREBASE_DATABASE_URL` | Firebase Realtime Database URL | `https://your-project-default-rtdb.region.firebasedatabase.app/` |
| `FIREBASE_CREDENTIALS_JSON` | Firebase service account JSON (or use local file) | `{"type":"service_account",...}` |
| `ONESIGNAL_APP_ID` | OneSignal App ID | `your-app-id-here` |
| `ONESIGNAL_API_KEY` | OneSignal REST API Key | `your-api-key-here` |
| `REVENUECAT_WEBHOOK_SECRET` | RevenueCat webhook secret token | `your-secret-here` |
| `BASE_URL` | Application base URL for email links | `https://your-domain.com` |
| `ADMIN_EMAIL_ADDRESS` | Admin email for bot detection alerts | `admin@your-domain.com` |
| `WARN_LINK_BASE_URL` | Base URL for admin warning links | `https://your-domain.com/` |

See `.env.example` for detailed descriptions and examples.

## 🏃 Running the Application

### Development Mode

```bash
go run main.go
```

The server will start on the port specified in `PORT` environment variable (default: 8090).

### Production Mode

```bash
go build -o shadow-streets-backend
./shadow-streets-backend
```

Or use a process manager like systemd, PM2, or Docker.

## 📁 Project Structure

```
.
├── assets/           # Language assets and translations
├── config/           # Configuration files
├── constants/        # Game constants and enums
├── controllers/      # HTTP request handlers
├── crons/            # Scheduled tasks and cron jobs
├── helpers/          # Utility functions and helpers
├── keys/             # Firebase service account key (gitignored)
├── middlewares/      # HTTP middlewares
├── migrations/       # Database migrations and seeds
├── models/           # Database models
├── routes/           # API route definitions
├── views/            # HTML templates and static files
├── main.go           # Application entry point
├── go.mod            # Go module dependencies
└── .env.example      # Environment variables template
```

## 🔧 Key Components

- **Controllers** - Handle HTTP requests and responses
- **Models** - Database schema and models using GORM
- **Helpers** - Business logic and utility functions
- **Crons** - Background jobs for game mechanics (healing, fights, auctions, etc.)
- **Middlewares** - Authentication, rate limiting, bot detection
- **Routes** - API endpoint definitions

## 🔐 Security

- All sensitive data (API keys, secrets, credentials) are stored in environment variables
- Database credentials are never hardcoded
- Firebase service account keys are gitignored
- Password hashing using bcrypt
- Token-based authentication

## 📝 API Documentation

API endpoints are defined in `routes/routes.go`. The main API routes are under `/api/` prefix.

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📄 License

This project is open source. Please check the repository for license information.

## 🆘 Support

For issues and questions, please open an issue on GitHub.

---

**Note**: Make sure to never commit your `.env` file or `keys/serviceAccountKey.json` to version control. These files contain sensitive information and are already in `.gitignore`.

