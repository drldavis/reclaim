# Reclaim — High-Level Overview

## Purpose

A mobile-first SaaS application for water disaster cleanup companies. Field techs use it on-site to document jobs — filling out the Demo Sheet to record demolition work performed at a property.

---

## Users

- **Field Techs** — primary users, working on-site via mobile
- No role separation in MVP; any authenticated user can perform any action

---

## Multi-Tenancy

Each cleanup company is an isolated tenant. Company A cannot access Company B's data. A company account contains its own users, jobs, and line items.

---

## Core Features (MVP)

### 1. Jobs
- A job represents a single cleanup engagement at a property
- Any user can create a job
- A job holds associated line items and room information

### 2. Rooms & Line Items
- A job has one or more rooms, added during job creation
- Field techs select pre-defined demolition items per room via an item picker
- Item quantities are entered inline per room and can be edited at any time from the Room view

---

## Out of Scope for MVP

- Role-based access control
- Web application
- PDF generation / submission packet delivery (deferred post-MVP)
- Regulatory compliance / data retention policies
- Custom form builder

---

## Platform

- iOS and Android (mobile-first)
- Web app deferred post-MVP

## Tech Stack

- Mobile: React Native (Expo managed workflow)
- API: Go / REST, deployed on Railway
- Database: PostgreSQL (Railway managed)
- Auth: Clerk
- Migrations: golang-migrate

---

## Open Questions

See `open_questions.md` for all open questions and decisions.
