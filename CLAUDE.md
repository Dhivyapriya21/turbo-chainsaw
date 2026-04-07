# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
npm run dev      # Start dev server at http://localhost:5173
npm run build    # Production build
npm run lint     # Run ESLint
npm run preview  # Preview production build
```

## Architecture

Single-page React app with no routing, no backend, and no persistence — all state lives in `useState` in `src/App.jsx`.

**Data model:** Each transaction has `{ id, description, amount, type, category, date }` where `type` is `"income"` or `"expense"` and `amount` is stored as a string (not a number) — this causes a bug in the summary calculations (`reduce` concatenates instead of summing).

**State in App.jsx:**
- `transactions` — array of transaction objects (seeded with hardcoded data)
- Form fields: `description`, `amount`, `type`, `category`
- Filter fields: `filterType`, `filterCategory`

**Categories** (fixed list): `food`, `housing`, `utilities`, `transport`, `entertainment`, `salary`, `other`

Styling is in `src/App.css` using plain CSS (no CSS framework).
