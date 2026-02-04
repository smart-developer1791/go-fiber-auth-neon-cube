# 🎲 Neon Cube Auth

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Fiber](https://img.shields.io/badge/Fiber-v2-00ACD7?style=for-the-badge&logo=go&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-Pure_Go-003B57?style=for-the-badge&logo=sqlite&logoColor=white)
![Tailwind](https://img.shields.io/badge/Tailwind-3.0-38B2AC?style=for-the-badge&logo=tailwind-css&logoColor=white)
![CSS3](https://img.shields.io/badge/CSS-3D_Transforms-1572B6?style=for-the-badge&logo=css3&logoColor=white)
![Render](https://img.shields.io/badge/Render-Deployed-46E3B7?style=for-the-badge&logo=render&logoColor=white)

**Revolutionary 3D rotating cube authentication with real CSS 3D transforms.** Login and Register forms on different cube faces with smooth rotation animation!

## ✨ Features

- 🎲 **Real 3D Cube Rotation** — Smooth CSS 3D transform between Login/Register
- 🌧️ **Matrix Digital Rain** — Animated katakana characters
- 💫 **Dual Neon Themes** — Cyan for Login, Magenta for Register
- 🔲 **Perspective Grid Floor** — Animated infinity grid
- 📺 **CRT Scanlines** — Retro monitor effect
- 🔮 **Floating Geometry** — Animated 3D shapes
- ⌨️ **Keyboard Navigation** — Arrow keys rotate cube
- ⚡ **Fiber Framework** — Express-style Go framework
- 🗄️ **Pure Go SQLite** — No CGO required

## 🎮 Controls

| Action | Method |
|--------|--------|
| Switch to Register | Click "Create One →" or press `→` |
| Switch to Login | Click "← Login Here" or press `←` |

## 🛠️ Tech Stack

| Technology | Purpose |
|------------|---------|
| Go Fiber v2 | Web framework |
| GORM | ORM |
| glebarez/sqlite | Pure Go SQLite driver |
| bcrypt | Password hashing |
| Tailwind CSS | Utility styling |
| CSS 3D Transforms | Cube rotation |

## 🚀 Quick Start

Clone the repository:

```bash
git clone https://github.com/smart-developer1791/go-fiber-auth-neon-cube
cd go-fiber-auth-neon-cube
```

Initialize dependencies and run:

```bash
go mod tidy
go run .
```

Open browser:

```text
http://localhost:3000
```

## 👤 Demo User

| Field | Value |
|-------|-------|
| Email | demo@example.com |
| Phone | +1 (555) 123-4567 |
| Password | demo2024 |

## 📁 Project Structure

```text
go-fiber-auth-neon-cube/
├── main.go              # Entry point & routes
├── database/
│   └── database.go      # DB connection & seeding
├── models/
│   └── user.go          # User model
├── handlers/
│   └── auth.go          # Auth handlers
├── templates/
│   ├── auth.html        # Single page with rotating cube
│   └── dashboard.html   # Dashboard after login
└── render.yaml
```

## 🎨 3D Cube Mechanics

The cube uses CSS `transform-style: preserve-3d` with two faces:

```css
/* Front face - Login */
transform: rotateY(0deg) translateZ(190px);

/* Right face - Register */
transform: rotateY(90deg) translateZ(190px);
```

Rotation is triggered by toggling `.show-register` class:

```css
.cube { transform: translateZ(-190px) rotateY(0deg); }
.cube.show-register { transform: translateZ(-190px) rotateY(-90deg); }
```

## 📝 API Routes

| Method | Route | Description |
|--------|-------|-------------|
| GET | /auth | Auth page with cube |
| POST | /login | Process login |
| POST | /register | Process registration |
| GET | /dashboard | Protected dashboard |
| POST | /logout | Logout user |

## 🌐 Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| PORT | 3000 | Server port |

---

## Deploy in 10 seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)
