# Project Agent Workflow

## Live Web Preview (`http://localhost:3000`)

Keep both local servers running so the user sees every change live in the browser:

1. **Frontend (`:3000`)**: runs Vite HMR (`pnpm dev` in `frontend/`). Start it as a background daemon if port `3000` is not listening.
2. **Backend (`:8080`)**: Go has no hot-reload. After any edit under `backend/`, build `backend/bin/server.exe`, stop the existing listener on port `8080`, and start the freshly built `backend/bin/server.exe` as a background daemon.
3. **Health gate**: confirm `http://127.0.0.1:8080/api/health` and `http://localhost:3000` both return HTTP `200` before reporting done.

## End-of-Task Delivery (Build, Commit, Push)

Run this sequence at the end of every completed task:

1. **Test and build** every touched stack:
   - `backend/`: `go test ./...` and `go build -o bin/server.exe ./cmd/server`
   - `frontend/`: `pnpm typecheck` and `pnpm build`
2. **Refresh live preview** using the Live Web Preview steps above so `:8080` and `:3000` serve the latest code.
3. **Commit and push**:
   - Inspect `git status` and stage only task-related files (keep `.env`, `POESESSID`, and `data/` untracked).
   - Commit with a concise conventional commit message (`feat:`, `fix:`, `style:`, `chore:`, `docs:`).
   - Push the current branch to `origin` (`git push`).

**Done criterion**: tests and builds pass with zero errors, `:8080/api/health` and `:3000` return `200` serving the updated code, working tree has no unstaged task edits, and `HEAD` matches `origin`.
