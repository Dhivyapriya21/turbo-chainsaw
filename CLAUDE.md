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

Single-page React app with no routing, no backend, and no persistence.

**Data model:** Each transaction has `{ id, description, amount, type, category, date }` where `type` is `"income"` or `"expense"` and `amount` is a number.

**Components:**
- `App.jsx` — root component; owns `transactions` state (seeded with hardcoded data) and passes it down to children
- `Summary.jsx` — receives `transactions`, computes `totalIncome`, `totalExpenses`, and `balance` internally
- `TransactionForm.jsx` — owns form state (`description`, `amount`, `type`, `category`); calls `onAdd` prop with the new transaction object on submit
- `TransactionList.jsx` — receives `transactions`, owns filter state (`filterType`, `filterCategory`) internally

**Categories** (fixed list): `food`, `housing`, `utilities`, `transport`, `entertainment`, `salary`, `other`

Styling is in `src/App.css` using plain CSS (no CSS framework).
