import { isServer } from "solid-js/web";

export interface CurrencyQuote {
  key: string;
  ruName: string;
  ninjaName: string;
  categoryRu: string;
  tierLabel?: string;
  minModLevel?: number;
  noteRu?: string;
  divinePrice: number;
  chaosPrice: number;
  exaltedPrice: number;
  volumeDivHr: number;
  change7dPct: number;
  sparkline?: number[];
  imageUrl?: string;
  source: string;
  isCoreCraft?: boolean;
}

export interface TradeFloorSnapshot {
  craftId: string;
  league?: string;
  whiteBaseDiv: number;
  prepBaseDiv: number;
  sellFloorDiv: number;
  sellHighDiv: number;
  listingsIB: number;
  isLive: boolean;
  source: string;
  updatedAt: string;
  lastError?: string;
}

export interface ScanStatus {
  running: boolean;
  league: string;
  total: number;
  scanned: number;
  liveCount: number;
  currentCraftId?: string;
  currentCraftRu?: string;
  waitingUntil?: string;
  cooldownUntil?: string;
  budgetNoteRu?: string;
  lastError?: string;
  startedAt?: string;
  updatedAt: string;
}

export interface CurrencyUsage {
  key: string;
  ruName: string;
  avgQty: number;
  unitDiv: number;
  avgCostDiv: number;
}

export interface StrategyStepDesc {
  titleRu: string;
  detailRu: string;
  orbsRu: string[];
  keyStep?: boolean;
}

export interface FlowSubStep {
  currencyKey: string;
  currencyRu: string;
  actionRu: string;
  unitPriceDiv: number;
  imageUrl?: string;
}

export interface ValuableMod {
  slotRu: string;
  nameRu: string;
  targetRu: string;
  priority: "must" | "high" | "bonus" | string;
  whyRu: string;
}

export interface FlowStep {
  stepNum: number;
  kind: "base" | "omen" | "orb" | "decision" | "finish";
  actionRu: string;
  currencyKey?: string;
  currencyRu: string;
  qtyLabel?: string;
  unitPriceDiv?: number;
  stageCostDiv?: number;
  remainingCostDiv?: number;
  estMarketDiv?: number;
  savingsDiv?: number;
  breakEvenBuyDiv?: number;
  marketBasisRu?: string;
  imageUrl?: string;
  detailRu?: string;
  expectedModsRu?: string;
  tradeUrl?: string;
  tradeLabelRu?: string;
  tradeHintRu?: string;
  chancePct?: number;
  onSuccessRu?: string;
  onFailRu?: string;
  failKind?: "" | "loop" | "reset" | "exit" | "restart";
  resetSteps?: FlowSubStep[];
  isKey?: boolean;
}

export interface VariantSimResult {
  variantId: string;
  nameRu: string;
  summaryRu: string;
  baseModeRu: string;
  baseCostDiv: number;
  trials: number;
  meanGrossCostDiv: number;
  meanExitRevenueDiv: number;
  meanNetCostDiv: number;
  medianCostDiv: number;
  p90CostDiv: number;
  avgBasesUsed: number;
  successPerBasePct: number;
  netMarginFloorDiv: number;
  netMarginHighDiv: number;
  roiFloorPct: number;
  roiHighPct: number;
  recommendedBankDiv: number;
  breakdown: CurrencyUsage[];
  stepsRu: StrategyStepDesc[];
  flow: FlowStep[];
  isWinner: boolean;
}

export interface CraftEvaluation {
  id: string;
  rank: number;
  slotRu: string;
  nameRu: string;
  basesRu: string;
  metaArchetypesRu: string;
  metaDemandPct: number;
  targetSpecRu: string;
  exitRuleRu: string;
  breakEvenHintRu?: string;
  whiteBaseLabelRu: string;
  prepBaseLabelRu: string;
  floor: TradeFloorSnapshot;
  sellFilterHint: string;
  baseFilterHint: string;
  sellTradeUrl?: string;
  baseTradeUrl?: string;
  valuableMods?: ValuableMod[];
  best: VariantSimResult;
  variants: VariantSimResult[];
  fitsBankroll: boolean;
  profitable: boolean;
  isTrap: boolean;
}

export interface MarketTrap {
  id: string;
  craftId: string;
  slotRu: string;
  nameRu: string;
  floorTextRu: string;
  floorDiv: number;
  estCraftDiv: number;
  netMarginDiv: number;
  roiPct: number;
  listingsIB: number;
  isLive: boolean;
  source: string;
  sellTradeUrl?: string;
  reasonRu: string;
  breakEvenRu: string;
}

export interface DashboardResponse {
  league: string;
  leagues: string[];
  divineToChaos: number;
  divineToExalted: number;
  chaosToExalted: number;
  updatedAt: string;
  liveConnected: boolean;
  sourceNoteRu: string;
  hasPoeSessId: boolean;
  trials: number;
  bankrollDiv: number;
  simDurationMs: number;
  scanStatus: ScanStatus;
  crafts: CraftEvaluation[];
  marketTraps: MarketTrap[];
  currencies: CurrencyQuote[];
}

export interface FloorOverride {
  whiteBaseDiv?: number;
  prepBaseDiv?: number;
  sellFloorDiv?: number;
  sellHighDiv?: number;
}

function apiBase(): string {
  if (isServer) {
    return process.env.API_INTERNAL_URL || "http://127.0.0.1:8080";
  }
  return "";
}

export async function fetchDashboard(params: {
  league?: string;
  trials?: number;
  bankroll?: number;
  refresh?: boolean;
}): Promise<DashboardResponse> {
  const qs = new URLSearchParams();
  if (params.league) qs.set("league", params.league);
  if (params.trials) qs.set("trials", String(params.trials));
  if (params.bankroll && params.bankroll > 0) qs.set("bankroll", String(params.bankroll));
  if (params.refresh) qs.set("refresh", "1");
  const res = await fetch(`${apiBase()}/api/dashboard?${qs.toString()}`);
  if (!res.ok) throw new Error(`Ошибка API (${res.status})`);
  return res.json();
}

export async function runSimulation(payload: {
  league: string;
  trials: number;
  bankrollDiv: number;
  currencyOverrides?: Record<string, number>;
  floorOverrides?: Record<string, FloorOverride>;
  persistFloors?: boolean;
}): Promise<DashboardResponse> {
  const res = await fetch(`${apiBase()}/api/simulate`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload)
  });
  if (!res.ok) throw new Error(`Ошибка симуляции (${res.status})`);
  return res.json();
}

export async function refreshTradeFloor(payload: {
  league: string;
  craftId: string;
  poesessid?: string;
}): Promise<{ floor?: TradeFloorSnapshot; error?: string }> {
  const res = await fetch(`${apiBase()}/api/trade/refresh`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload)
  });
  return res.json();
}

export async function saveTradeConfig(poesessid: string): Promise<{ hasPoeSessId: boolean }> {
  const res = await fetch(`${apiBase()}/api/config`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ poesessid })
  });
  if (!res.ok) throw new Error(`Ошибка сохранения (${res.status})`);
  return res.json();
}

export async function startMarketScan(league: string, force = false): Promise<ScanStatus> {
  const res = await fetch(`${apiBase()}/api/market/scan`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ league, force })
  });
  if (!res.ok) throw new Error(`Ошибка запуска скана (${res.status})`);
  return res.json();
}

export async function stopMarketScan(): Promise<ScanStatus> {
  const res = await fetch(`${apiBase()}/api/market/scan/stop`, { method: "POST" });
  if (!res.ok) throw new Error(`Ошибка остановки скана (${res.status})`);
  return res.json();
}

export async function fetchScanStatus(): Promise<ScanStatus> {
  const res = await fetch(`${apiBase()}/api/market/scan/status`);
  if (!res.ok) throw new Error(`Ошибка статуса скана (${res.status})`);
  return res.json();
}

export function fmtDiv(v: number): string {
  if (!Number.isFinite(v)) return "—";
  if (Math.abs(v) >= 10) return `${v.toFixed(1)} Бож.`;
  if (Math.abs(v) >= 0.5) return `${v.toFixed(2)} Бож.`;
  return `${v.toFixed(3)} Бож.`;
}

export function fmtSignedDiv(v: number): string {
  if (!Number.isFinite(v)) return "—";
  const sign = v > 0 ? "+" : "";
  return `${sign}${v.toFixed(1)} Бож.`;
}

export function fmtSmartPrice(divVal: number, divToChaos: number, divToEx: number): string {
  if (!Number.isFinite(divVal) || divVal <= 0) return "—";
  if (divVal >= 0.9) return `${divVal.toFixed(divVal >= 10 ? 1 : 2)} Бож.`;
  const chaos = divVal * divToChaos;
  if (chaos >= 0.8) return `${chaos.toFixed(chaos >= 10 ? 0 : 1)} Хаос.`;
  const ex = divVal * divToEx;
  return `${ex.toFixed(ex >= 10 ? 0 : 1)} Возв.`;
}

export function fmtPct(v: number): string {
  if (!Number.isFinite(v)) return "—";
  const sign = v > 0 ? "+" : "";
  return `${sign}${v.toFixed(0)}%`;
}

export function fmtTime(iso: string): string {
  if (!iso) return "—";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleTimeString("ru-RU", { hour: "2-digit", minute: "2-digit", second: "2-digit" });
}
