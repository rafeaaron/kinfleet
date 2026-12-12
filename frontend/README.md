# Frontend

Web app for Kinfleet.

- Framework: Next.js (App Router, TypeScript, Tailwind CSS)
- Deploy: Vercel

## Run

```bash
cp .env.example .env.local   # fill in values; never commit .env.local
npm install
npm run dev
```

Open http://localhost:3000. The Go backend is expected at `NEXT_PUBLIC_API_URL`.

## Scripts

- `npm run dev`: development server
- `npm run lint`: ESLint
- `npm run build`: production build
- `npm start`: serve the production build

## Vercel

- Root directory: `frontend`
- Framework preset: Next.js
- Environment variables: the ones in `.env.example`
