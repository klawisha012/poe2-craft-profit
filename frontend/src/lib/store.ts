import { createEffect, createSignal } from "solid-js";
import { createStore, reconcile } from "solid-js/store";
import type { SortDir, SortState } from "~/components/SortTh";
import type { DashboardResponse, FloorOverride, ScanStatus } from "~/lib/api";

export type ActiveTab = "crafts" | "currencies" | "traps" | "settings";
export type CraftSortKey = "name" | "margin" | "ev" | "sellFloor" | "roi" | "bank" | "base" | "listings";
export type CurrencySortKey = "ruName" | "categoryRu" | "divinePrice" | "chaosPrice" | "exaltedPrice" | "change7dPct" | "override";
export type TrapSortKey = "nameRu" | "floorDiv" | "estCraftDiv" | "netMarginDiv" | "listingsIB" | "reasonRu";
export type BreakdownSortKey = "ruName" | "avgQty" | "unitDiv" | "avgCostDiv";

export interface PersistedUiState {
  league: string;
  trials: number;
  bankroll: number;
  onlyFitsBank: boolean;
  onlyProfitable: boolean;
  slotFilter: string;
  activeTab: ActiveTab;
  selectedCraftId: string;
  selectedVariants: Record<string, string>;
  floorOverrides: Record<string, FloorOverride>;
  currencyOverrides: Record<string, number>;
  curSearch: string;
  curCategory: string;
  onlyCoreCur: boolean;
  craftSort: SortState<CraftSortKey>;
  currencySort: SortState<CurrencySortKey>;
  trapSort: SortState<TrapSortKey>;
  breakdownSort: SortState<BreakdownSortKey>;
}

export const STORAGE_KEY = "poe2_craft_profit_ui_v1";

const ACTIVE_TABS: readonly ActiveTab[] = ["crafts", "currencies", "traps", "settings"];
const CRAFT_SORT_KEYS: readonly CraftSortKey[] = ["name", "margin", "ev", "sellFloor", "roi", "bank", "base", "listings"];
const CURRENCY_SORT_KEYS: readonly CurrencySortKey[] = ["ruName", "categoryRu", "divinePrice", "chaosPrice", "exaltedPrice", "change7dPct", "override"];
const TRAP_SORT_KEYS: readonly TrapSortKey[] = ["nameRu", "floorDiv", "estCraftDiv", "netMarginDiv", "listingsIB", "reasonRu"];
const BREAKDOWN_SORT_KEYS: readonly BreakdownSortKey[] = ["ruName", "avgQty", "unitDiv", "avgCostDiv"];

export function defaultUiState(): PersistedUiState {
  return {
    league: "Conquerors of Wraeclast",
    trials: 4000,
    bankroll: 0,
    onlyFitsBank: false,
    onlyProfitable: false,
    slotFilter: "Все слоты",
    activeTab: "crafts",
    selectedCraftId: "",
    selectedVariants: {},
    floorOverrides: {},
    currencyOverrides: {},
    curSearch: "",
    curCategory: "Все",
    onlyCoreCur: false,
    craftSort: { key: "margin", dir: "desc" },
    currencySort: { key: "divinePrice", dir: "desc" },
    trapSort: { key: "netMarginDiv", dir: "asc" },
    breakdownSort: { key: "avgCostDiv", dir: "desc" }
  };
}

function isDir(v: unknown): v is SortDir {
  return v === "asc" || v === "desc";
}

function parseSort<K extends string>(raw: unknown, allowed: readonly K[], fallback: SortState<K>): SortState<K> {
  if (!raw || typeof raw !== "object") return fallback;
  const obj = raw as Record<string, unknown>;
  if (typeof obj.key === "string" && (allowed as readonly string[]).includes(obj.key) && isDir(obj.dir)) {
    return { key: obj.key as K, dir: obj.dir };
  }
  return fallback;
}

function parseNumberMap(raw: unknown): Record<string, number> {
  if (!raw || typeof raw !== "object" || Array.isArray(raw)) return {};
  const out: Record<string, number> = {};
  for (const [k, v] of Object.entries(raw as Record<string, unknown>)) {
    if (typeof v === "number" && Number.isFinite(v) && v > 0) {
      out[k] = v;
    }
  }
  return out;
}

function parseStringMap(raw: unknown): Record<string, string> {
  if (!raw || typeof raw !== "object" || Array.isArray(raw)) return {};
  const out: Record<string, string> = {};
  for (const [k, v] of Object.entries(raw as Record<string, unknown>)) {
    if (typeof v === "string" && v.length > 0) {
      out[k] = v;
    }
  }
  return out;
}

function parseFloorMap(raw: unknown): Record<string, FloorOverride> {
  if (!raw || typeof raw !== "object" || Array.isArray(raw)) return {};
  const out: Record<string, FloorOverride> = {};
  for (const [k, v] of Object.entries(raw as Record<string, unknown>)) {
    if (!v || typeof v !== "object" || Array.isArray(v)) continue;
    const o = v as Record<string, unknown>;
    const item: FloorOverride = {};
    const num = (x: unknown) => (typeof x === "number" && Number.isFinite(x) && x >= 0 ? x : undefined);
    const w = num(o.whiteBaseDiv);
    const p = num(o.prepBaseDiv);
    const sl = num(o.sellFloorDiv);
    const sh = num(o.sellHighDiv);
    if (w !== undefined) item.whiteBaseDiv = w;
    if (p !== undefined) item.prepBaseDiv = p;
    if (sl !== undefined && sl > 0) item.sellFloorDiv = sl;
    if (sh !== undefined && sh > 0) item.sellHighDiv = sh;
    if (Object.keys(item).length > 0) out[k] = item;
  }
  return out;
}

// Validates untrusted JSON from localStorage before applying it to the reactive store.
export function parsePersistedState(rawJson: string | null): PersistedUiState {
  const def = defaultUiState();
  if (!rawJson) return def;
  try {
    const parsed = JSON.parse(rawJson);
    if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) return def;
    const p = parsed as Record<string, unknown>;
    return {
      league: typeof p.league === "string" && p.league.trim() ? p.league : def.league,
      trials: typeof p.trials === "number" && [2000, 4000, 10000].includes(p.trials) ? p.trials : def.trials,
      bankroll: typeof p.bankroll === "number" && Number.isFinite(p.bankroll) && p.bankroll >= 0 ? p.bankroll : def.bankroll,
      onlyFitsBank: typeof p.onlyFitsBank === "boolean" ? p.onlyFitsBank : def.onlyFitsBank,
      onlyProfitable: typeof p.onlyProfitable === "boolean" ? p.onlyProfitable : def.onlyProfitable,
      slotFilter: typeof p.slotFilter === "string" && p.slotFilter ? p.slotFilter : def.slotFilter,
      activeTab: typeof p.activeTab === "string" && (ACTIVE_TABS as readonly string[]).includes(p.activeTab)
        ? (p.activeTab as ActiveTab)
        : def.activeTab,
      selectedCraftId: typeof p.selectedCraftId === "string" ? p.selectedCraftId : def.selectedCraftId,
      selectedVariants: parseStringMap(p.selectedVariants),
      floorOverrides: parseFloorMap(p.floorOverrides),
      currencyOverrides: parseNumberMap(p.currencyOverrides),
      curSearch: typeof p.curSearch === "string" ? p.curSearch : def.curSearch,
      curCategory: typeof p.curCategory === "string" && p.curCategory ? p.curCategory : def.curCategory,
      onlyCoreCur: typeof p.onlyCoreCur === "boolean" ? p.onlyCoreCur : def.onlyCoreCur,
      craftSort: parseSort(p.craftSort, CRAFT_SORT_KEYS, def.craftSort),
      currencySort: parseSort(p.currencySort, CURRENCY_SORT_KEYS, def.currencySort),
      trapSort: parseSort(p.trapSort, TRAP_SORT_KEYS, def.trapSort),
      breakdownSort: parseSort(p.breakdownSort, BREAKDOWN_SORT_KEYS, def.breakdownSort)
    };
  } catch {
    return def;
  }
}

// Module-level SolidJS store survives route/page changes and syncs to localStorage on the client.
const [uiState, setUiState] = createStore<PersistedUiState>(defaultUiState());
const [hydrated, setHydrated] = createSignal(false);

// In-memory cache of last fetched dashboard & scan state so route transitions don't blank the screen.
const [cachedDashboard, setCachedDashboard] = createSignal<DashboardResponse | null>(null);
const [cachedScanState, setCachedScanState] = createSignal<ScanStatus | null>(null);

let storageListenerAttached = false;

export function hydrateUiState(): PersistedUiState {
  if (typeof window === "undefined") return defaultUiState();
  if (!hydrated()) {
    try {
      const next = parsePersistedState(window.localStorage.getItem(STORAGE_KEY));
      setUiState(reconcile(next));
    } catch {
      // localStorage blocked (e.g. strict privacy mode); keep in-memory store.
    }
    setHydrated(true);
  }
  if (!storageListenerAttached) {
    storageListenerAttached = true;
    window.addEventListener("storage", (ev) => {
      if (ev.key !== STORAGE_KEY) return;
      const next = parsePersistedState(ev.newValue);
      setUiState(reconcile(next));
    });
  }
  return uiState;
}

export function attachUiPersistence() {
  createEffect(() => {
    if (!hydrated() || typeof window === "undefined") return;
    // JSON.stringify traverses every nested store property so all updates trigger persistence.
    const serialized = JSON.stringify(uiState);
    try {
      window.localStorage.setItem(STORAGE_KEY, serialized);
    } catch {
      // Ignore quota / private-mode write errors.
    }
  });
}

export {
  uiState,
  setUiState,
  hydrated as uiHydrated,
  cachedDashboard,
  setCachedDashboard,
  cachedScanState,
  setCachedScanState
};
