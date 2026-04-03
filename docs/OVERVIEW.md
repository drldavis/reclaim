# Reclaim — High-Level Overview

## Purpose

A mobile-first SaaS application for water disaster cleanup companies. Field techs use it on-site to document jobs — filling out industry-standard forms, capturing photo evidence per task, and assembling everything into a submission packet for insurance companies.

---

## Users

- **Field Techs** — primary users, working on-site via mobile
- No role separation in MVP; any authenticated user can perform any action

---

## Multi-Tenancy

Each cleanup company is an isolated tenant. Company A cannot access Company B's data. A company account contains its own users, jobs, and documents.

---

## Core Features (MVP)

### 1. Jobs
- A job represents a single cleanup engagement at a property
- Any user can create a job
- A job holds all associated tasks and documents

### 2. Tasks (Line Items)
- Techs add tasks to a job on-site as work is discovered
- Each task requires at least one photo as evidence
- Task details (fields beyond photo) TBD

### 3. Documents
- Pre-built form templates filled out on-site via mobile
- Forms are static (same fields every time)

### 4. Submission Packet
- Bundles all job documents and task photos into a deliverable
- Format and delivery mechanism TBD

---

## Out of Scope for MVP

- Role-based access control
- Web application
- Offline mode
- Regulatory compliance / data retention policies
- Submission packet delivery (email, portal integrations, etc.)
- Custom form builder

---

## Platform

- iOS and Android (mobile-first)
- Web app deferred post-MVP

## Tech Stack

- TBD

---

## Open Questions

1. Where do photos go? How are they linked to tasks and jobs?
2. Do PM sign-offs on completed work items need to appear as a drawn/typed signature in the PDF, or is "Approved by [Name] on [Date]" sufficient for insurance companies?
