# Mahin Qureshi portfolio

Personal developer portfolio using a Go standard library (net/http) REST API and plain HTML, CSS and JavaScript. The frontend renders the API responses; it does not contain duplicate portfolio data.

## Project structure

```
backend/
  main.go          Entry point
  application.go   HTTP server
  routes.go        API routes and local frontend serving
  handlers/        HTTP request and response handling
  services/        Project filtering, contact validation and email delivery
  repository/      Portfolio content (no database needed)
  models/          Request and response structs
  auth.go          JWT authentication and role authorization
  middleware/      CORS and rate limits
  utils/           JSON responses
  export.go        Read-only API snapshots for GitHub Pages
frontend/
  index.html       Page markup and templates
  css/style.css    Responsive design
  js/config.js     Public API URL
  js/api.js        HTTP requests
  js/app.js        Render data and handle UI events
  js/animations.js
  js/theme.js      Light/dark theme switch
  images/          Portfolio images
  Mahin-Qureshi-Resume.pdf       Downloadable resume
```

## Run locally

Install Go 1.25 or newer. From the repository root:

```sh
cd backend
go mod download
go run .
```

Open http://localhost:8080. Go serves both the API and frontend; no npm installation is needed. The default port is 8080. Set PORT or FRONTEND_DIR in the environment if needed.

Try http://localhost:8080/api/v1/profile or use Postman.

## API routes

| Method | Path | Purpose |
| --- | --- | --- |
| GET | /api/v1/health | Server health |
| GET | /api/v1/profile | Profile and career highlights |
| GET | /api/v1/experience | Work experience |
| GET | /api/v1/skills | Skills and categories |
| GET | /api/v1/social-links | Social profiles |
| GET | /api/v1/expertise | Engineering expertise |
| GET | /api/v1/projects | Project list and category options |
| GET | /api/v1/projects?type=backend | Filter projects on the server |
| GET | /api/v1/projects/sports-apis | Single project details |
| GET | /api/v1/contact-types | Accepted inquiry types |
| POST | /api/v1/contact | Validate and send an inquiry |
| POST | /api/v1/auth/login | Exchange admin credentials for a JWT |
| GET | /api/v1/auth/me | Authenticated identity |
| POST | /api/v1/auth/logout | Revoke the current access token in this process |
| GET | /api/v1/admin/overview | Admin-only summary |

## Authentication

Public portfolio APIs remain accessible to visitors. Admin APIs use short-lived JWT bearer tokens and a separate role authorization middleware. The backend uses bcrypt hashes and a randomly generated signing secret. See [admin setup](backend/AUTH_SETUP.md) for local configuration, Postman requests, and limitations.

## Test

```sh
cd backend
go mod download
go test -race ./...
go vet ./...
```

Contact tests use a mock sender or a local test HTTP server; they do not send real emails. With Node.js 22+ installed, run `node --test tests/api.test.mjs` from the repository root to check the frontend API client.

## Deployment

GitHub Pages publishes the frontend through GitHub Actions. Set the Pages source to GitHub Actions in repository settings. The deployment workflow exports read-only JSON from the Go API and publishes the frontend after a merge to master.

To enable live API calls, deploy the backend over HTTPS and set the Actions variable `PORTFOLIO_API_BASE` to its URL ending in `/api/v1`. Without it, the website uses static JSON and the contact form opens an email draft. See [contact setup](backend/CONTACT_SETUP.md) for email delivery configuration.
