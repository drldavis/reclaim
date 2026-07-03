export type CatalogItem = {
  name: string;
  isJobLevel: boolean;
  /** Unit of measurement displayed next to the count (SF, LF, HR). */
  unit?: string;
  /** Overrides `unit` based on a selected choice, e.g. { Laminate: 'LF' }. */
  unitBySelection?: Record<string, string>;
  /** Named boolean flags shown as checkboxes, in display order. */
  booleans: string[];
  /** Pick-one selection groups; each inner array is one group of choices. */
  selections?: string[][];
};

/** The universal after-hours flag — first checkbox on every item. */
export const AH = 'After Hours';

/**
 * Resolves the unit to display for an item given its current selections.
 * unitBySelection wins when one of its choices is selected (e.g. Detach Vanity
 * Counter Top is measured in LF for Laminate but SF for Any Solid).
 */
export function unitForValue(
  item: CatalogItem,
  selections: Record<string, string> | undefined,
): string | null {
  if (item.unitBySelection && selections) {
    for (const choice of Object.values(selections)) {
      const unit = item.unitBySelection[choice];
      if (unit) return unit;
    }
  }
  return item.unit ?? null;
}

export function findCatalogItem(name: string): CatalogItem | null {
  return CATALOG_ITEMS.find((i) => i.name === name) ?? null;
}

// Annotations transcribed from the paper demo sheet (docs/images/demo_sheet.png
// front + back). Every line item carries the After Hours flag; units come from
// the sheet's "SF=/LF=" markers, selections from slash-divided choices, and
// extra booleans from "[ ]" checkboxes.
export const CATALOG_ITEMS: CatalogItem[] = [
  { name: 'Contents Manipulation', isJobLevel: false, booleans: [AH], selections: [['S', 'M', 'L', 'XL']] },
  { name: 'Water Extraction', isJobLevel: false, unit: 'SF', booleans: [AH], selections: [['Hard Surface', 'Carpet']] },
  { name: 'Plastic Protection/Cover Contents - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Containment Plastic - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Zippers', isJobLevel: false, booleans: [AH] },
  { name: 'Detach Door', isJobLevel: false, booleans: [AH] },
  { name: 'Floor Protection', isJobLevel: false, unit: 'SF', booleans: [AH], selections: [['Plastic', 'Paper']] },
  { name: 'Block Furniture', isJobLevel: false, booleans: [AH], selections: [['S', 'M', 'L', 'XL']] },
  { name: 'Temporary Decon Chamber #', isJobLevel: false, booleans: [AH] },
  { name: 'Refrigerator', isJobLevel: false, booleans: [AH], selections: [['Detach', 'Reset']] },
  { name: 'Washing Machine', isJobLevel: false, booleans: [AH], selections: [['Detach', 'Reset']] },
  { name: 'Dryer', isJobLevel: false, booleans: [AH], selections: [['Detach', 'Reset'], ['ELC', 'Gas']] },
  { name: 'Dishwasher', isJobLevel: false, booleans: [AH], selections: [['Detach', 'Reset']] },
  { name: 'Stove', isJobLevel: false, booleans: [AH], selections: [['Detach', 'Reset'], ['ELC', 'Gas']] },
  { name: 'Garbage Disposal', isJobLevel: false, booleans: [AH], selections: [['Detach', 'Reset']] },
  { name: 'Detach Water Softener or RO', isJobLevel: false, booleans: [AH], selections: [['Softener', 'RO']] },
  { name: 'Lift Carpet for Drying - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Tear Out Carpet - SF', isJobLevel: false, unit: 'SF', booleans: [AH, 'Glued Down'] },
  { name: 'Tear Out Carpet Pad - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Tear Out Tack Strip - LF', isJobLevel: false, unit: 'LF', booleans: [AH] },
  { name: 'Tear Out Laminate/Floating Floor - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Tear Out Wood Floor - SF', isJobLevel: false, unit: 'SF', booleans: [AH, 'Glued over Concrete'] },
  { name: 'Tear Out Tile - SF', isJobLevel: false, unit: 'SF', booleans: [AH, 'Glued over Concrete'] },
  { name: 'Tear Out Vinyl - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Tear Out Subfloor', isJobLevel: false, booleans: [AH] },
  { name: "Tear Out Drywall up to 2' High - LF", isJobLevel: false, unit: 'LF', booleans: [AH] },
  { name: "Tear Out Drywall up to 4' High - LF", isJobLevel: false, unit: 'LF', booleans: [AH] },
  { name: 'Tear Out Drywall - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Tear Out Plaster - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Tear Out Paneling/Plywood - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Tear Out Insulation', isJobLevel: false, unit: 'SF', booleans: [AH, 'Crawl Space'] },
  { name: 'Baseboard - LF', isJobLevel: false, unit: 'LF', booleans: [AH, 'Grouted In'] },
  { name: 'Tear Out Trim / Door Casing - LF', isJobLevel: false, unit: 'LF', booleans: [AH] },
  { name: 'Detach Upper Cabinets - LF', isJobLevel: false, unit: 'LF', booleans: [AH] },
  { name: 'Detach Lower Cabinets - LF', isJobLevel: false, unit: 'LF', booleans: [AH] },
  { name: 'Detach Full Height Cabinets - LF', isJobLevel: false, unit: 'LF', booleans: [AH] },
  { name: 'Detach Lowers & Prop Countertops - LF', isJobLevel: false, unit: 'LF', booleans: [AH] },
  { name: 'Detach Countertop - Granite/Solid Surface - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Detach Countertop - Tile - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Detach Countertop Laminate - LF', isJobLevel: false, unit: 'LF', booleans: [AH] },
  { name: 'Detach Backsplash - LF', isJobLevel: false, unit: 'LF', booleans: [AH] },
  { name: 'Tear Out Toe Kick - LF', isJobLevel: false, unit: 'LF', booleans: [AH] },
  { name: 'Detach Vanity Lower Cab/Single Unit - LF', isJobLevel: false, unit: 'LF', booleans: [AH], selections: [['Lower', 'Unit']] },
  {
    name: 'Detach Vanity Counter Top',
    isJobLevel: false,
    booleans: [AH],
    selections: [['Laminate', 'Any Solid']],
    unitBySelection: { Laminate: 'LF', 'Any Solid': 'SF' },
  },
  { name: 'Detach Sink - Single (remove from counter)', isJobLevel: false, booleans: [AH] },
  { name: 'Detach Sink - Double (remove from counter)', isJobLevel: false, booleans: [AH] },
  { name: 'Detach Sink - Pedestal', isJobLevel: false, booleans: [AH] },
  { name: 'Tear Out Surround', isJobLevel: false, unit: 'SF', booleans: [AH], selections: [['Tile', 'Panels']] },
  { name: 'Tear Out Surround - Fiberglass (1 Piece)', isJobLevel: false, booleans: [AH] },
  { name: 'Tear Out Tile Shower (walls + floor) - SF', isJobLevel: false, unit: 'SF', booleans: [AH], selections: [['Tub', 'Shower']] },
  { name: 'Tear Out Shower Pan - Fiberglass', isJobLevel: false, booleans: [AH] },
  { name: 'Tear Out Shower Pan - Concrete - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Tear Out Tub', isJobLevel: false, booleans: [AH] },
  { name: 'Shower Door(s)', isJobLevel: false, booleans: [AH], selections: [['Regular', 'XL']] },
  { name: 'Shower Enclosure (ex. Glass wall/half wall) - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Shower/Tub - Spout/Head/Handle', isJobLevel: false, booleans: [AH], selections: [['Spout', 'Head', 'Handle']] },
  { name: 'Detach Mirror - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Detach Supply Line', isJobLevel: false, booleans: [AH] },
  { name: 'Detach P-Trap', isJobLevel: false, booleans: [AH] },
  { name: 'Angle Stop - Cap #', isJobLevel: false, booleans: [AH] },
  { name: 'Angle Stop - Replace #', isJobLevel: false, booleans: [AH] },
  { name: 'Cap Plumbing Line #', isJobLevel: false, booleans: [AH] },
  { name: 'Toilet', isJobLevel: false, booleans: [AH], selections: [['Detach', 'Reset']] },
  { name: 'Water Heater', isJobLevel: false, booleans: [AH], selections: [['Detach', 'Reset']] },
  { name: 'Install Temp Sink', isJobLevel: false, booleans: [AH] },
  { name: 'Temp Sink - Detach/Reset', isJobLevel: false, booleans: [AH], selections: [['Detach', 'Reset']] },
  { name: 'HVAC', isJobLevel: false, booleans: [AH], selections: [['Detach', 'Reset']] },
  { name: 'Mask Vents', isJobLevel: false, booleans: [AH] },
  { name: 'Cat 1/2 Cleaning', isJobLevel: false, booleans: [AH] },
  { name: 'HEPA Vacuuming - HR', isJobLevel: false, unit: 'HR', booleans: [AH] },
  { name: 'Apply Antimicrobial - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Cat 3 Cleaning', isJobLevel: false, booleans: [AH] },
  { name: 'HEPA Vacuuming - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Apply Antimicrobial - SF (Cat 3)', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Clean/Sanitize Surface/Pre - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Clean/Sanitize Surface/Post - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Clean Studs Heavy - SF', isJobLevel: false, unit: 'SF', booleans: [AH] },
  { name: 'Sealing/Encapsulation/Wire Brush', isJobLevel: false, booleans: [AH] },
  // Job-level items: quantities stored under the "job" sentinel key
  { name: 'PPE - Suit Per Job #', isJobLevel: true, booleans: [AH] },
  { name: 'PPE - Respirator Per Job #', isJobLevel: true, booleans: [AH], selections: [['Full', 'Half']] },
  { name: 'PPE - 2 Pack Cartridge #', isJobLevel: true, booleans: [AH], selections: [['HEPA', 'Vapor']] },
  { name: 'Haul Debris - # Truck Loads', isJobLevel: true, booleans: [AH] },
  { name: 'Haul Debris - Dumpster #', isJobLevel: true, booleans: [AH] },
  { name: 'HEPA Vac Filter', isJobLevel: true, booleans: [AH] },
  { name: 'Air Scrubber HEPA Filter', isJobLevel: true, booleans: [AH] },
];

export const ROOM_ITEMS = CATALOG_ITEMS.filter((i) => !i.isJobLevel);
export const JOB_ITEMS = CATALOG_ITEMS.filter((i) => i.isJobLevel);
