# Overview

`sorrel` is a single-page application that is a combination of:

1. Menu publisher
2. Meal planner
3. Grocery organizer

## Commands

1. Test all builds with `yarn run build`
2. Verify changes with `yarn run check`

## Application Structure

### Frontend

(Located in `.`)

The frontend is a multi-page Svelte + TypeScript site built to be served completely as a static site, and connect to a hosted API server (the `sorrel` backend)

Rules:

1. All frontend components should be implemented as reusable `shadcn` components, built on this appluication's custom components library. If a one-off UI interaction needs to be assembled, first determine if it does not already exist, then prefer implementing a new component over writing a one-off component to save time.
2. All UI design should be mobile-first, and desktop second. Pages should all contain a configurable dark and light mode
3. All API paths should be strongly-typed, and use codecs wherever possible. Never resort to `as` to escape the type system

### Backend

(Located in `./backend/`)

The backend is a statically compiled Go binary, which implements a single SQLite backing store. All state not local to the page itself is expected to persist in this data store.

# Coding Guidelines

1. DRY your code up as much as possible. If there's an existing pattern that you see that could be improved, don't hesitate to review it and look for improvements
