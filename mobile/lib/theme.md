# Reclaim — Color Palette

## Brand — Amber

| Name | Hex | Usage |
|------|-----|-------|
| Amber 300 | `#FCD34D` | Hover tints, light fills |
| Amber 400 | `#FBBF24` | Accent bar, highlights |
| Amber 500 | `#F5930B` | Primary button, focus borders, selected stripe |
| Amber 600 | `#D97706` | Button hover state |
| Amber 700 | `#B45309` | Text on amber backgrounds |

**Rule:** Pick ONE amber stop per component. Never use more than two amber stops in the same view.

---

## Backgrounds & Surfaces

| Name | Hex | Usage |
|------|-----|-------|
| Base | `#0F172A` | App background |
| Surface 1 | `#111827` | Cards, sheets |
| Surface 2 | `#1F2937` | Input fields, nested surfaces |
| Border | `#374151` | Default borders |
| Border muted | `#1F2937` | Subtle dividers |

---

## Text

| Name | Hex | Usage |
|------|-----|-------|
| Primary | `#F9FAFB` | Headings, values, primary labels |
| Secondary | `#D1D5DB` | Body text, field values |
| Muted | `#9CA3AF` | Supporting text, sublabels |
| Hint | `#6B7280` | Placeholder text, field labels |

---

## Semantic

| Name | Hex | Usage |
|------|-----|-------|
| Success | `#34D399` | Job created, completion states |
| Warning | `#FDE68A` | Non-critical alerts |
| Danger | `#F87171` | Delete actions, error states |
| Info | `#60A5FA` | Informational callouts |

> Semantic colors are intentionally distinct from Amber. Never use Amber to mean success, warning, or error.

---

## Component Tokens

### Primary button — Create Job
- Background: `#F5930B`
- Text: `#1C0A00`
- Hover background: `#D97706`
- No gradients — flat fill only

### Cancel button
- Background: `transparent`
- Text: `#9CA3AF` (muted foreground)
- No border

### Delete button (default)
- Background: `transparent`
- Border: `1px solid rgba(248, 113, 113, 0.3)`
- Text: `#F87171`

### Delete button (hover / press)
- Background: `#EF4444`
- Text: `#fff`

### Input field
- Background: `#1F2937`
- Border: `1px solid #374151`
- Focus border: `1px solid #F5930B`
- Focus ring: `0 0 0 3px rgba(245, 147, 11, 0.15)`
- Text: `#D1D5DB`
- Label: `#6B7280`

### Selected card (e.g. Living Room)
- Background: `rgba(245, 147, 11, 0.07)`
- Border: `1px solid rgba(245, 147, 11, 0.18)`
- Left stripe: `3px solid #F5930B`
- Title: `#E5E7EB`
- Subtitle: `#6B7280`

### Accent bar (top of card)
- Height: `3px`
- Color: `#F5930B`

---

## Usage Rules

1. **Amber is the only brand color.** Don't mix in a second accent.
2. **Amber fills one thing per screen** — the primary button. Everywhere else it appears as a border, stripe, or tint only.
3. **Semantic colors stand alone.** Green = success. Red = danger. Neither overlaps with amber.
4. **Ghost delete by default.** Only fill red on hover/press to add friction against accidental taps.
5. **Dark text on amber surfaces** (`#1C0A00`), never white — amber is too light for white text to pass contrast.