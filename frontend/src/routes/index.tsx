import { For, Match, Show, Switch, createEffect, createMemo, createResource, createSignal, onCleanup, onMount, untrack } from "solid-js";
import { CraftInspector } from "~/components/CraftInspector";
import { SortTh, compareText, toggleSort } from "~/components/SortTh";
import {
  FloorOverride,
  fetchDashboard,
  fetchScanStatus,
  fmtDiv,
  fmtPct,
  fmtSignedDiv,
  fmtSmartPrice,
  fmtTime,
  refreshTradeFloor,
  runSimulation,
  saveTradeConfig,
  startMarketScan,
  stopMarketScan
} from "~/lib/api";
import {
  CraftSortKey,
  CurrencySortKey,
  TrapSortKey,
  attachUiPersistence,
  cachedDashboard,
  cachedScanState,
  hydrateUiState,
  setCachedDashboard,
  setCachedScanState,
  setUiState,
  uiState
} from "~/lib/store";

const CRAFT_SORT_OPTIONS: { key: CraftSortKey; label: string; defaultDir: "asc" | "desc" }[] = [
  { key: "margin", label: "Чистая маржа", defaultDir: "desc" },
  { key: "ev", label: "Затраты EV", defaultDir: "asc" },
  { key: "sellFloor", label: "Мин. цена продажи", defaultDir: "desc" },
  { key: "roi", label: "Окупаемость (ROI)", defaultDir: "desc" },
  { key: "bank", label: "Банк P90", defaultDir: "asc" },
  { key: "base", label: "Цена базы (МВ)", defaultDir: "asc" },
  { key: "listings", label: "Лоты МВ", defaultDir: "desc" },
  { key: "name", label: "Название (А–Я)", defaultDir: "asc" }
];

const CURRENCY_SORT_OPTIONS: { key: CurrencySortKey; label: string; defaultDir: "asc" | "desc" }[] = [
  { key: "divinePrice", label: "Цена в Божеств.", defaultDir: "desc" },
  { key: "chaosPrice", label: "Цена в Хаосах", defaultDir: "desc" },
  { key: "exaltedPrice", label: "Цена в Возвыш.", defaultDir: "desc" },
  { key: "change7dPct", label: "Изменение за 7д %", defaultDir: "desc" },
  { key: "ruName", label: "Название (А–Я)", defaultDir: "asc" },
  { key: "categoryRu", label: "Категория", defaultDir: "asc" },
  { key: "override", label: "Своя цена", defaultDir: "desc" }
];

const TRAP_SORT_OPTIONS: { key: TrapSortKey; label: string; defaultDir: "asc" | "desc" }[] = [
  { key: "netMarginDiv", label: "Маржа / Убыток", defaultDir: "asc" },
  { key: "floorDiv", label: "Мин. цена МВ", defaultDir: "desc" },
  { key: "estCraftDiv", label: "Затраты EV", defaultDir: "desc" },
  { key: "listingsIB", label: "Лотов МВ", defaultDir: "desc" },
  { key: "nameRu", label: "Название (А–Я)", defaultDir: "asc" },
  { key: "reasonRu", label: "Причина", defaultDir: "asc" }
];

export default function Home() {
  // Ephemeral UI status (never persisted to localStorage; POESESSID stays in memory only).
  const [busy, setBusy] = createSignal(false);
  const [tradeBusy, setTradeBusy] = createSignal(false);
  const [tradeError, setTradeError] = createSignal("");
  const [globalError, setGlobalError] = createSignal("");
  const [poeSessInput, setPoeSessInput] = createSignal("");
  const [sessSavedMsg, setSessSavedMsg] = createSignal("");
  const [nowMs, setNowMs] = createSignal(Date.now());
  const [mobileControlsOpen, setMobileControlsOpen] = createSignal(false);
  const [mobileInspectorOpen, setMobileInspectorOpen] = createSignal(false);

  attachUiPersistence();

  onMount(() => {
    const prevLeague = uiState.league;
    const prevTrials = uiState.trials;
    const prevBankroll = uiState.bankroll;
    const restored = hydrateUiState();
    const resourceWillRefetch =
      restored.league !== prevLeague ||
      restored.trials !== prevTrials ||
      restored.bankroll !== prevBankroll;
    const hasOverrides =
      Object.keys(restored.floorOverrides).length > 0 ||
      Object.keys(restored.currencyOverrides).length > 0;
    if (hasOverrides && !resourceWillRefetch) {
      void triggerSimulation(restored.floorOverrides, restored.currencyOverrides, false);
    }
    const onKey = (ev: KeyboardEvent) => {
      if (ev.key === "Escape" && mobileInspectorOpen()) {
        setMobileInspectorOpen(false);
      }
    };
    window.addEventListener("keydown", onKey);
    onCleanup(() => window.removeEventListener("keydown", onKey));
  });

  const [initialData, { refetch }] = createResource(
    () => ({ league: uiState.league, trials: uiState.trials, bankroll: uiState.bankroll }),
    async (src) => {
      const hasOverrides =
        Object.keys(uiState.floorOverrides).length > 0 ||
        Object.keys(uiState.currencyOverrides).length > 0;
      if (hasOverrides) {
        return runSimulation({
          league: src.league,
          trials: src.trials,
          bankrollDiv: src.bankroll,
          floorOverrides: uiState.floorOverrides,
          currencyOverrides: uiState.currencyOverrides,
          persistFloors: false
        });
      }
      return fetchDashboard({ league: src.league, trials: src.trials, bankroll: src.bankroll });
    }
  );

  createEffect(() => {
    const loaded = initialData();
    if (loaded) {
      setCachedDashboard(loaded);
      setCachedScanState(loaded.scanStatus);
      // Untrack selectedCraftId so clicking a row never re-runs this effect and overwrites live cachedDashboard.
      const currentId = untrack(() => uiState.selectedCraftId);
      if (loaded.crafts.length > 0 && !loaded.crafts.some((c) => c.id === currentId)) {
        setUiState("selectedCraftId", loaded.crafts[0].id);
      }
    }
  });

  const isScanning = createMemo(() => Boolean(cachedScanState()?.running));

  // Poll Trade2 scan status while a full-market scan is running and refresh rankings incrementally.
  createEffect(() => {
    if (!isScanning()) return;
    let lastScanned = untrack(() => cachedScanState()?.scanned ?? 0);
    const id = setInterval(async () => {
      try {
        const next = await fetchScanStatus();
        setCachedScanState(next);
        if (next.scanned !== lastScanned || !next.running) {
          lastScanned = next.scanned;
          const fresh = await runSimulation({
            league: uiState.league,
            trials: uiState.trials,
            bankrollDiv: uiState.bankroll,
            floorOverrides: uiState.floorOverrides,
            currencyOverrides: uiState.currencyOverrides,
            persistFloors: false
          });
          setCachedDashboard(fresh);
          setCachedScanState(fresh.scanStatus);
        }
      } catch {
        // Ignore transient poll errors; next tick retries.
      }
    }, 3000);
    onCleanup(() => clearInterval(id));
  });

  const data = createMemo(() => cachedDashboard() ?? initialData() ?? null);
  const currentScan = createMemo(() => cachedScanState() ?? data()?.scanStatus ?? null);

  // Tick a 1s clock only while a scan pause countdown is visible so the timer counts down smoothly.
  createEffect(() => {
    if (!currentScan()?.waitingUntil) return;
    setNowMs(Date.now());
    const id = setInterval(() => setNowMs(Date.now()), 1000);
    onCleanup(() => clearInterval(id));
  });

  const waitRemainSec = createMemo(() => {
    const until = currentScan()?.waitingUntil;
    if (!until) return 0;
    const diff = Math.ceil((new Date(until).getTime() - nowMs()) / 1000);
    return diff > 0 ? diff : 0;
  });

  const craftSlots = createMemo(() => {
    const d = data();
    if (!d) return ["Все слоты"];
    const set = new Set<string>(["Все слоты"]);
    for (const c of d.crafts) {
      if (c.slotRu) set.add(c.slotRu);
    }
    return Array.from(set);
  });

  const visibleCrafts = createMemo(() => {
    const d = data();
    if (!d) return [];
    let base = d.crafts;
    if (uiState.slotFilter !== "Все слоты") {
      base = base.filter((c) => c.slotRu === uiState.slotFilter);
    }
    if (uiState.onlyProfitable) {
      base = base.filter((c) => !c.isTrap);
    }
    if (uiState.onlyFitsBank && uiState.bankroll > 0) {
      base = base.filter((c) => c.fitsBankroll);
    }
    const { key, dir } = uiState.craftSort;
    const mult = dir === "asc" ? 1 : -1;
    return [...base].sort((a, b) => {
      let diff = 0;
      switch (key) {
        case "name":
          diff = compareText(a.nameRu, b.nameRu);
          break;
        case "margin":
          diff = a.best.netMarginFloorDiv - b.best.netMarginFloorDiv;
          break;
        case "ev":
          diff = a.best.meanNetCostDiv - b.best.meanNetCostDiv;
          break;
        case "sellFloor":
          diff = a.floor.sellFloorDiv - b.floor.sellFloorDiv;
          break;
        case "roi":
          diff = a.best.roiFloorPct - b.best.roiFloorPct;
          break;
        case "bank":
          diff = a.best.recommendedBankDiv - b.best.recommendedBankDiv;
          break;
        case "base":
          diff = a.best.baseCostDiv - b.best.baseCostDiv;
          break;
        case "listings":
          diff = a.floor.listingsIB - b.floor.listingsIB;
          break;
      }
      return diff !== 0 ? diff * mult : a.rank - b.rank;
    });
  });

  const sortedTraps = createMemo(() => {
    const d = data();
    if (!d) return [];
    const { key, dir } = uiState.trapSort;
    const mult = dir === "asc" ? 1 : -1;
    return [...d.marketTraps].sort((a, b) => {
      let diff = 0;
      switch (key) {
        case "nameRu":
          diff = compareText(a.nameRu, b.nameRu);
          break;
        case "floorDiv":
          diff = a.floorDiv - b.floorDiv;
          break;
        case "estCraftDiv":
          diff = a.estCraftDiv - b.estCraftDiv;
          break;
        case "netMarginDiv":
          diff = a.netMarginDiv - b.netMarginDiv;
          break;
        case "listingsIB":
          diff = a.listingsIB - b.listingsIB;
          break;
        case "reasonRu":
          diff = compareText(a.reasonRu, b.reasonRu);
          break;
      }
      return diff * mult;
    });
  });

  const selectedCraft = createMemo(() => {
    const list = visibleCrafts();
    if (list.length === 0) return data()?.crafts[0] ?? null;
    return list.find((c) => c.id === uiState.selectedCraftId) ?? list[0];
  });

  const avgVisibleMargin = createMemo(() => {
    const list = visibleCrafts();
    if (list.length === 0) return 0;
    return list.reduce((s, c) => s + c.best.netMarginFloorDiv, 0) / list.length;
  });

  const currencyCategories = createMemo(() => {
    const d = data();
    if (!d) return ["Все"];
    const set = new Set<string>(["Все"]);
    for (const q of d.currencies) set.add(q.categoryRu);
    return Array.from(set);
  });

  const filteredCurrencies = createMemo(() => {
    const d = data();
    if (!d) return [];
    const q = uiState.curSearch.trim().toLowerCase();
    const cat = uiState.curCategory;
    const coreOnly = uiState.onlyCoreCur;
    const filtered = d.currencies.filter((c) => {
      if (coreOnly && !c.isCoreCraft) return false;
      if (cat !== "Все" && c.categoryRu !== cat) return false;
      if (!q) return true;
      return c.ruName.toLowerCase().includes(q) || c.ninjaName.toLowerCase().includes(q);
    });
    const { key, dir } = uiState.currencySort;
    const mult = dir === "asc" ? 1 : -1;
    const ov = uiState.currencyOverrides;
    return [...filtered].sort((a, b) => {
      let diff = 0;
      switch (key) {
        case "ruName":
          diff = compareText(a.ruName, b.ruName);
          break;
        case "categoryRu":
          diff = compareText(a.categoryRu, b.categoryRu);
          break;
        case "divinePrice":
          diff = a.divinePrice - b.divinePrice;
          break;
        case "chaosPrice":
          diff = a.chaosPrice - b.chaosPrice;
          break;
        case "exaltedPrice":
          diff = a.exaltedPrice - b.exaltedPrice;
          break;
        case "change7dPct":
          diff = a.change7dPct - b.change7dPct;
          break;
        case "override":
          diff = (ov[a.key] ?? -1) - (ov[b.key] ?? -1);
          break;
      }
      return diff !== 0 ? diff * mult : compareText(a.ruName, b.ruName);
    });
  });

  async function triggerLiveRefresh() {
    setBusy(true);
    setGlobalError("");
    try {
      const fresh = await fetchDashboard({
        league: uiState.league,
        trials: uiState.trials,
        bankroll: uiState.bankroll,
        refresh: true
      });
      setCachedDashboard(fresh);
      setCachedScanState(fresh.scanStatus);
    } catch (err) {
      setGlobalError(err instanceof Error ? err.message : "Не удалось обновить курсы");
    } finally {
      setBusy(false);
    }
  }

  async function handleToggleFullScan() {
    setGlobalError("");
    try {
      if (currentScan()?.running) {
        const st = await stopMarketScan();
        setCachedScanState(st);
      } else {
        const st = await startMarketScan(uiState.league, false);
        setCachedScanState(st);
      }
    } catch (err) {
      setGlobalError(err instanceof Error ? err.message : "Ошибка скана Trade2");
    }
  }

  async function triggerSimulation(
    nextFloors: Record<string, FloorOverride>,
    nextCurrencies: Record<string, number>,
    persistFloors = false
  ) {
    setBusy(true);
    setGlobalError("");
    try {
      const res = await runSimulation({
        league: uiState.league,
        trials: uiState.trials,
        bankrollDiv: uiState.bankroll,
        floorOverrides: nextFloors,
        currencyOverrides: nextCurrencies,
        persistFloors
      });
      setCachedDashboard(res);
      setCachedScanState(res.scanStatus);
    } catch (err) {
      setGlobalError(err instanceof Error ? err.message : "Ошибка пересчёта");
    } finally {
      setBusy(false);
    }
  }

  async function handleFloorOverride(craftId: string, ov: FloorOverride) {
    const next = { ...uiState.floorOverrides, [craftId]: ov };
    setUiState("floorOverrides", next);
    await triggerSimulation(next, uiState.currencyOverrides, true);
  }

  async function handleCurrencyOverride(key: string, valStr: string) {
    const n = Number(valStr.replace(",", "."));
    const next = { ...uiState.currencyOverrides };
    if (!Number.isFinite(n) || n <= 0) {
      delete next[key];
    } else {
      next[key] = n;
    }
    setUiState("currencyOverrides", next);
    await triggerSimulation(uiState.floorOverrides, next, false);
  }

  async function handleRefreshTrade(craftId: string) {
    setTradeBusy(true);
    setTradeError("");
    try {
      const res = await refreshTradeFloor({
        league: uiState.league,
        craftId,
        poesessid: poeSessInput().trim() || undefined
      });
      if (res.error) {
        setTradeError(res.error);
      } else {
        await triggerSimulation(uiState.floorOverrides, uiState.currencyOverrides, false);
      }
    } catch (err) {
      setTradeError(err instanceof Error ? err.message : "Ошибка запроса Trade2");
    } finally {
      setTradeBusy(false);
    }
  }

  async function handleSaveSession(e: Event) {
    e.preventDefault();
    setSessSavedMsg("");
    try {
      const res = await saveTradeConfig(poeSessInput().trim());
      setSessSavedMsg(
        res.hasPoeSessId
          ? "POESESSID сохранён в памяти сервера — можно обновлять Мгновенный выкуп с Trade2."
          : "POESESSID очищен."
      );
      refetch();
    } catch (err) {
      setSessSavedMsg(err instanceof Error ? err.message : "Ошибка сохранения");
    }
  }

  function handleRowKeyDown(craftId: string, idx: number, e: KeyboardEvent) {
    const list = visibleCrafts();
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      setUiState("selectedCraftId", craftId);
    } else if (e.key === "ArrowDown" && idx + 1 < list.length) {
      e.preventDefault();
      setUiState("selectedCraftId", list[idx + 1].id);
    } else if (e.key === "ArrowUp" && idx > 0) {
      e.preventDefault();
      setUiState("selectedCraftId", list[idx - 1].id);
    }
  }

  return (
    <main class="ts-ledger-room">
      <div class="title-row">
        <h1 class="title">Калькулятор маржи крафта PoE 2</h1>
        <div class="mobile-header-actions">
          <button
            type="button"
            class="btn btn-quiet"
            disabled={busy()}
            onClick={triggerLiveRefresh}
            aria-label="Обновить курсы"
          >
            {busy() ? "…" : "↻ Курсы"}
          </button>
          <button
            type="button"
            class="btn btn-quiet"
            classList={{ "btn-primary": mobileControlsOpen() }}
            aria-expanded={mobileControlsOpen()}
            onClick={() => setMobileControlsOpen((v) => !v)}
          >
            {mobileControlsOpen() ? "Скрыть" : "Параметры"}
          </button>
        </div>
      </div>

      {/* Shared controls in one row on desktop, collapsible panel on phone */}
      <div class="tools" classList={{ "mobile-open": mobileControlsOpen() }}>
        <label class="ctrl">
          <span>Лига</span>
          <select
            class="ctrl-select"
            value={uiState.league}
            onChange={(e) => setUiState("league", e.currentTarget.value)}
          >
            <For each={data()?.leagues ?? ["Conquerors of Wraeclast"]}>
              {(lg) => <option value={lg}>{lg}</option>}
            </For>
          </select>
        </label>

        <label class="ctrl">
          <span>Мой банк (Бож.)</span>
          <input
            class="ctrl-input ctrl-input-num"
            type="number"
            min="0"
            step="5"
            placeholder="Любой"
            value={uiState.bankroll || ""}
            onInput={(e) => {
              const v = Number(e.currentTarget.value);
              setUiState("bankroll", Number.isFinite(v) && v > 0 ? v : 0);
            }}
          />
        </label>

        <label class="ctrl">
          <span>Итераций</span>
          <select
            class="ctrl-select"
            value={String(uiState.trials)}
            onChange={(e) => setUiState("trials", Number(e.currentTarget.value))}
          >
            <option value="2000" selected={uiState.trials === 2000}>2 000</option>
            <option value="4000" selected={uiState.trials === 4000}>4 000</option>
            <option value="10000" selected={uiState.trials === 10000}>10 000</option>
          </select>
        </label>

        <button
          type="button"
          class="btn"
          disabled={busy()}
          onClick={triggerLiveRefresh}
        >
          {busy() ? "Обновление…" : "Обновить курсы"}
        </button>

        <button
          type="button"
          class="btn btn-primary"
          onClick={handleToggleFullScan}
        >
          {currentScan()?.running
            ? `Стоп скан (${currentScan()!.scanned}/${currentScan()!.total})`
            : "Сканировать рынок (Trade2)"}
        </button>
      </div>

      {/* View switcher + bankroll toggle */}
      <div class="nav-row">
        <div class="view-tabs" role="tablist" aria-label="Разделы калькулятора">
          <button
            type="button"
            role="tab"
            aria-selected={uiState.activeTab === "crafts"}
            class="view-tab"
            classList={{ active: uiState.activeTab === "crafts" }}
            onClick={() => setUiState("activeTab", "crafts")}
          >
            Рейтинг крафтов ({data()?.crafts.length ?? 0})
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={uiState.activeTab === "currencies"}
            class="view-tab"
            classList={{ active: uiState.activeTab === "currencies" }}
            onClick={() => setUiState("activeTab", "currencies")}
          >
            Биржа валют ({data()?.currencies.length ?? 0})
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={uiState.activeTab === "traps"}
            class="view-tab"
            classList={{ active: uiState.activeTab === "traps" }}
            onClick={() => setUiState("activeTab", "traps")}
          >
            Ловушки рынка ({data()?.marketTraps.length ?? 0})
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={uiState.activeTab === "settings"}
            class="view-tab"
            classList={{ active: uiState.activeTab === "settings" }}
            onClick={() => setUiState("activeTab", "settings")}
          >
            Настройки Trade2
          </button>
        </div>

        <Show when={uiState.activeTab === "crafts"}>
          <div class="slot-pills">
            <For each={craftSlots()}>
              {(slot) => (
                <button
                  type="button"
                  class="slot-pill"
                  classList={{ active: uiState.slotFilter === slot }}
                  onClick={() => setUiState("slotFilter", slot)}
                >
                  {slot}
                </button>
              )}
            </For>
            <label class="ctrl" style={{ cursor: "pointer", "margin-left": "0.35rem" }}>
              <input
                type="checkbox"
                checked={uiState.onlyProfitable}
                onChange={(e) => setUiState("onlyProfitable", e.currentTarget.checked)}
              />
              <span>Только прибыльные</span>
            </label>
            <Show when={uiState.bankroll > 0}>
              <label class="ctrl" style={{ cursor: "pointer" }}>
                <input
                  type="checkbox"
                  checked={uiState.onlyFitsBank}
                  onChange={(e) => setUiState("onlyFitsBank", e.currentTarget.checked)}
                />
                <span>До банка P90 ({uiState.bankroll} Бож.)</span>
              </label>
            </Show>
          </div>
        </Show>
      </div>

      {/* Scope reconciliation strip */}
      <div class="scope" aria-live="polite">
        <Show when={data()} fallback={<span>Загружаю живые курсы с poe.ninja…</span>}>
          {(d) => (
            <>
              <span class="scope-item">
                Курс: <strong>1 Бож. = {d().divineToChaos.toFixed(2)} Хаос. = {d().divineToExalted.toFixed(0)} Возв.</strong>
              </span>
              <span class="scope-item">
                Ниш: <strong>{visibleCrafts().length} из {d().crafts.length}</strong> (ловушек: <strong>{d().marketTraps.length}</strong>)
              </span>
              <span class="scope-item">
                Trade2 МВ онлайн: <strong>{currentScan()?.liveCount ?? 0} / {currentScan()?.total ?? d().crafts.length}</strong>
                <Show when={waitRemainSec() > 0}>
                  {" "}• пауза {waitRemainSec()}с (резерв браузера)
                </Show>
                <Show when={waitRemainSec() === 0 && currentScan()?.running && currentScan()?.currentCraftRu}>
                  {" "}• скан: {currentScan()!.currentCraftRu}
                </Show>
                <Show when={!currentScan()?.running && currentScan()?.budgetNoteRu}>
                  {" "}• {currentScan()!.budgetNoteRu}
                </Show>
              </span>
              <span class="scope-item">
                {d().sourceNoteRu} • {fmtTime(d().updatedAt)}
              </span>
            </>
          )}
        </Show>
        <Show when={currentScan()?.lastError}>
          <span class="scope-warn">{currentScan()!.lastError}</span>
        </Show>
        <Show when={globalError()}>
          <span class="scope-warn">{globalError()}</span>
        </Show>
      </div>

      {/* Main Workspace */}
      <div class="work">
        <Switch>
          <Match when={uiState.activeTab === "crafts"}>
            <Show
              when={data()}
              fallback={<div class="panel" style={{ padding: "1.2rem" }}>Запуск симулятора Монте-Карло…</div>}
            >
              {(d) => (
                <div class="split-workspace">
                  {/* Mobile sort bar + touch-friendly craft cards (<= 767px) */}
                  <div class="mobile-only-stack">
                    <div class="mobile-sort-bar">
                      <label class="mobile-sort-label">
                        <span>Сортировка</span>
                        <select
                          class="ctrl-select mobile-sort-select"
                          value={uiState.craftSort.key}
                          onChange={(e) => {
                            const key = e.currentTarget.value as CraftSortKey;
                            const meta = CRAFT_SORT_OPTIONS.find((o) => o.key === key);
                            setUiState("craftSort", { key, dir: meta?.defaultDir ?? "desc" });
                          }}
                        >
                          <For each={CRAFT_SORT_OPTIONS}>
                            {(opt) => <option value={opt.key}>{opt.label}</option>}
                          </For>
                        </select>
                      </label>
                      <button
                        type="button"
                        class="btn mobile-dir-btn"
                        aria-label="Сменить направление сортировки"
                        onClick={() =>
                          setUiState("craftSort", {
                            key: uiState.craftSort.key,
                            dir: uiState.craftSort.dir === "desc" ? "asc" : "desc"
                          })
                        }
                      >
                        {uiState.craftSort.dir === "desc" ? "↓ Убыв." : "↑ Возр."}
                      </button>
                    </div>

                    <div class="mobile-card-list">
                      <For
                        each={visibleCrafts()}
                        fallback={
                          <div class="panel mobile-empty">
                            Нет крафтов, укладывающихся в фильтр ({uiState.bankroll > 0 ? `банк ${uiState.bankroll} Бож.` : uiState.slotFilter}).
                          </div>
                        }
                      >
                        {(item) => (
                          <article
                            class="panel m-card"
                            classList={{
                              selected: selectedCraft()?.id === item.id,
                              "over-bank": uiState.bankroll > 0 && !item.fitsBankroll
                            }}
                            onClick={() => {
                              setUiState("selectedCraftId", item.id);
                              setTradeError("");
                              setMobileInspectorOpen(true);
                            }}
                          >
                            <div class="m-card-head">
                              <div class="m-card-title-col">
                                <div class="m-card-title">
                                  <span class="m-rank">#{item.rank}</span> {item.nameRu}
                                </div>
                                <div class="m-card-badges">
                                  <span class={item.floor.isLive ? "badge badge-live" : "badge badge-est"}>
                                    {item.floor.isLive ? "МВ онлайн" : "оценка"}
                                  </span>
                                  <Show when={item.isTrap}>
                                    <span class="badge badge-trap">Ловушка</span>
                                  </Show>
                                  <span class="m-slot-tag">{item.slotRu}</span>
                                </div>
                              </div>
                              <div
                                class="m-card-margin"
                                classList={{
                                  "val-profit": item.best.netMarginFloorDiv > 0,
                                  "val-loss": item.best.netMarginFloorDiv <= 0
                                }}
                              >
                                {fmtSignedDiv(item.best.netMarginFloorDiv)}
                                <span class="m-card-roi">{fmtPct(item.best.roiFloorPct)}</span>
                              </div>
                            </div>

                            <div class="m-kpi-row">
                              <div class="m-kpi">
                                <span class="m-kpi-k">Затраты EV</span>
                                <span class="m-kpi-v">{fmtDiv(item.best.meanNetCostDiv)}</span>
                              </div>
                              <div class="m-kpi">
                                <span class="m-kpi-k">Мин. цена</span>
                                <span class="m-kpi-v">{item.floor.sellFloorDiv.toFixed(0)} Бож.</span>
                              </div>
                              <div class="m-kpi">
                                <span class="m-kpi-k">Банк P90</span>
                                <span class="m-kpi-v">{item.best.recommendedBankDiv.toFixed(0)} Бож.</span>
                              </div>
                              <div class="m-kpi">
                                <span class="m-kpi-k">База (МВ)</span>
                                <span class="m-kpi-v">
                                  {fmtSmartPrice(item.best.baseCostDiv, d().divineToChaos, d().divineToExalted)}
                                </span>
                              </div>
                            </div>

                            <div class="m-card-foot">
                              <span class="m-card-meta">
                                {item.best.baseModeRu} • {item.floor.listingsIB} лот.
                              </span>
                              <div class="m-card-foot-right">
                                <Show when={item.sellTradeUrl}>
                                  {(url) => (
                                    <a
                                      class="trade-link"
                                      href={url()}
                                      target="_blank"
                                      rel="noopener noreferrer"
                                      onClick={(e) => e.stopPropagation()}
                                    >
                                      Trade2 ↗
                                    </a>
                                  )}
                                </Show>
                                <span class="m-open-cue">Схема →</span>
                              </div>
                            </div>
                          </article>
                        )}
                      </For>
                    </div>
                  </div>

                  <div class="panel table-scroll desktop-table-wrap">
                    <table class="ledger-table">
                      <caption>
                        Нажмите заголовок любого столбца для сортировки. Нажмите строку для просмотра сметы, шагов и ручной правки цен.
                      </caption>
                      <thead>
                        <tr>
                          <SortTh column="name" state={uiState.craftSort} onToggle={(c) => setUiState("craftSort", toggleSort(uiState.craftSort, c, "asc"))}>
                            Предмет и оптимальная стратегия
                          </SortTh>
                          <SortTh column="margin" numeric state={uiState.craftSort} onToggle={(c) => setUiState("craftSort", toggleSort(uiState.craftSort, c, "desc"))}>
                            Чистая маржа
                          </SortTh>
                          <SortTh column="ev" numeric state={uiState.craftSort} onToggle={(c) => setUiState("craftSort", toggleSort(uiState.craftSort, c, "asc"))}>
                            Затраты EV
                          </SortTh>
                          <SortTh column="sellFloor" numeric state={uiState.craftSort} onToggle={(c) => setUiState("craftSort", toggleSort(uiState.craftSort, c, "desc"))}>
                            Мин. цена
                          </SortTh>
                          <SortTh column="roi" numeric state={uiState.craftSort} onToggle={(c) => setUiState("craftSort", toggleSort(uiState.craftSort, c, "desc"))}>
                            ROI
                          </SortTh>
                          <SortTh column="bank" numeric state={uiState.craftSort} onToggle={(c) => setUiState("craftSort", toggleSort(uiState.craftSort, c, "asc"))}>
                            Банк P90
                          </SortTh>
                          <SortTh column="base" numeric state={uiState.craftSort} onToggle={(c) => setUiState("craftSort", toggleSort(uiState.craftSort, c, "asc"))}>
                            База (МВ)
                          </SortTh>
                          <SortTh column="listings" numeric state={uiState.craftSort} onToggle={(c) => setUiState("craftSort", toggleSort(uiState.craftSort, c, "desc"))}>
                            Лоты МВ
                          </SortTh>
                        </tr>
                      </thead>
                      <tbody>
                        <For
                          each={visibleCrafts()}
                          fallback={
                            <tr>
                              <td colspan="8" style={{ padding: "1.2rem", color: "var(--muted)" }}>
                                Нет крафтов, укладывающихся в банк P90 ({uiState.bankroll} Бож.). Снимите фильтр или увеличьте банк.
                              </td>
                            </tr>
                          }
                        >
                          {(item, idx) => (
                            <tr
                              tabindex="0"
                              classList={{
                                selected: selectedCraft()?.id === item.id,
                                "over-bank": uiState.bankroll > 0 && !item.fitsBankroll
                              }}
                              onClick={() => {
                                setUiState("selectedCraftId", item.id);
                                setTradeError("");
                              }}
                              onKeyDown={(e) => handleRowKeyDown(item.id, idx(), e)}
                            >
                              <th scope="row">
                                #{item.rank} {item.nameRu}
                                <span class={item.floor.isLive ? "badge badge-live" : "badge badge-est"}>
                                  {item.floor.isLive ? "МВ онлайн" : "оценка"}
                                </span>
                                <Show when={item.isTrap}>
                                  <span class="badge badge-trap">Ловушка</span>
                                </Show>
                                <Show when={item.sellTradeUrl}>
                                  {(url) => (
                                    <a
                                      class="trade-link"
                                      href={url()}
                                      target="_blank"
                                      rel="noopener noreferrer"
                                      title={item.sellFilterHint}
                                      onClick={(e) => e.stopPropagation()}
                                    >
                                      Trade2 ↗
                                    </a>
                                  )}
                                </Show>
                                <span class="row-sub">
                                  {item.slotRu} • {item.best.baseModeRu} • спрос ~{item.metaDemandPct.toFixed(0)}%
                                </span>
                              </th>
                              <td
                                data-number=""
                                classList={{
                                  "val-profit": item.best.netMarginFloorDiv > 0,
                                  "val-loss": item.best.netMarginFloorDiv <= 0
                                }}
                              >
                                {fmtSignedDiv(item.best.netMarginFloorDiv)}
                              </td>
                              <td data-number="">{fmtDiv(item.best.meanNetCostDiv)}</td>
                              <td data-number="">{item.floor.sellFloorDiv.toFixed(0)} Бож.</td>
                              <td
                                data-number=""
                                classList={{
                                  "val-profit": item.best.roiFloorPct > 0,
                                  "val-loss": item.best.roiFloorPct <= 0
                                }}
                              >
                                {fmtPct(item.best.roiFloorPct)}
                              </td>
                              <td data-number="">{item.best.recommendedBankDiv.toFixed(0)} Бож.</td>
                              <td data-number="">
                                {fmtSmartPrice(item.best.baseCostDiv, d().divineToChaos, d().divineToExalted)}
                              </td>
                              <td data-number="" class="val-muted">
                                {item.floor.listingsIB}
                              </td>
                            </tr>
                          )}
                        </For>
                      </tbody>
                      <Show when={visibleCrafts().length > 0}>
                        <tfoot>
                          <tr>
                            <th scope="row">
                              Средняя маржа ({visibleCrafts().length} из {d().crafts.length})
                            </th>
                            <td data-number="" class="val-profit">
                              {fmtSignedDiv(avgVisibleMargin())}
                            </td>
                            <td colspan="6" data-number="" class="val-muted">
                              Строго Мгновенный выкуп + группировка по аккаунту
                            </td>
                          </tr>
                        </tfoot>
                      </Show>
                    </table>
                  </div>

                  <Show when={selectedCraft()}>
                    {(craft) => (
                      <div
                        class="inspector-shell"
                        classList={{ "mobile-open": mobileInspectorOpen() }}
                        role={mobileInspectorOpen() ? "dialog" : undefined}
                        aria-modal={mobileInspectorOpen() ? "true" : undefined}
                      >
                        <div class="mobile-inspector-bar">
                          <button
                            type="button"
                            class="btn btn-quiet"
                            onClick={() => setMobileInspectorOpen(false)}
                          >
                            ← К списку
                          </button>
                          <span class="mobile-insp-bar-title">
                            #{craft().rank} {craft().nameRu}
                          </span>
                          <span
                            class="mobile-insp-bar-margin"
                            classList={{
                              "val-profit": craft().best.netMarginFloorDiv > 0,
                              "val-loss": craft().best.netMarginFloorDiv <= 0
                            }}
                          >
                            {fmtSignedDiv(craft().best.netMarginFloorDiv)}
                          </span>
                        </div>
                        <CraftInspector
                          craft={craft()}
                          divToChaos={d().divineToChaos}
                          divToExalted={d().divineToExalted}
                          simBusy={busy()}
                          tradeBusy={tradeBusy()}
                          tradeError={tradeError()}
                          onApplyOverride={handleFloorOverride}
                          onRefreshTrade={handleRefreshTrade}
                        />
                      </div>
                    )}
                  </Show>
                </div>
              )}
            </Show>
          </Match>

          <Match when={uiState.activeTab === "currencies"}>
            <Show when={data()}>
              {(d) => (
                <div class="panel">
                  <div class="toolbar-inline">
                    <label class="ctrl">
                      <span>Поиск валюты</span>
                      <input
                        class="ctrl-input"
                        type="search"
                        placeholder="Например: Предзнаменование света, Древняя челюсть…"
                        value={uiState.curSearch}
                        onInput={(e) => setUiState("curSearch", e.currentTarget.value)}
                      />
                    </label>
                    <label class="ctrl">
                      <span>Категория</span>
                      <select
                        class="ctrl-select"
                        value={uiState.curCategory}
                        onChange={(e) => setUiState("curCategory", e.currentTarget.value)}
                      >
                        <For each={currencyCategories()}>
                          {(cat) => <option value={cat}>{cat}</option>}
                        </For>
                      </select>
                    </label>
                    <label class="ctrl" style={{ cursor: "pointer" }}>
                      <input
                        type="checkbox"
                        checked={uiState.onlyCoreCur}
                        onChange={(e) => setUiState("onlyCoreCur", e.currentTarget.checked)}
                      />
                      <span>Только сферы крафта (симулятор)</span>
                    </label>
                    <span class="status-note">
                      Показано {filteredCurrencies().length} из {d().currencies.length} живых позиций биржи poe.ninja.
                    </span>
                  </div>

                  {/* Mobile currency sort + cards (<= 767px) */}
                  <div class="mobile-only-stack mobile-pad-stack">
                    <div class="mobile-sort-bar">
                      <label class="mobile-sort-label">
                        <span>Сортировка</span>
                        <select
                          class="ctrl-select mobile-sort-select"
                          value={uiState.currencySort.key}
                          onChange={(e) => {
                            const key = e.currentTarget.value as CurrencySortKey;
                            const meta = CURRENCY_SORT_OPTIONS.find((o) => o.key === key);
                            setUiState("currencySort", { key, dir: meta?.defaultDir ?? "desc" });
                          }}
                        >
                          <For each={CURRENCY_SORT_OPTIONS}>
                            {(opt) => <option value={opt.key}>{opt.label}</option>}
                          </For>
                        </select>
                      </label>
                      <button
                        type="button"
                        class="btn mobile-dir-btn"
                        aria-label="Сменить направление сортировки"
                        onClick={() =>
                          setUiState("currencySort", {
                            key: uiState.currencySort.key,
                            dir: uiState.currencySort.dir === "desc" ? "asc" : "desc"
                          })
                        }
                      >
                        {uiState.currencySort.dir === "desc" ? "↓ Убыв." : "↑ Возр."}
                      </button>
                    </div>

                    <div class="mobile-card-list">
                      <For each={filteredCurrencies()}>
                        {(q) => (
                          <div class="m-cur-card">
                            <div class="m-cur-head">
                              <div class="m-cur-name">
                                {q.tierLabel ? `${q.tierLabel} ` : ""}
                                {q.ruName}
                              </div>
                              <span class="m-slot-tag">{q.categoryRu}</span>
                            </div>
                            <Show when={q.minModLevel || q.noteRu}>
                              <div class="row-sub">
                                {q.minModLevel ? `Мин. ур. свойства: ${q.minModLevel}` : ""}
                                {q.minModLevel && q.noteRu ? " • " : ""}
                                {q.noteRu ?? ""}
                              </div>
                            </Show>
                            <div class="m-kpi-row">
                              <div class="m-kpi">
                                <span class="m-kpi-k">Божеств.</span>
                                <span class="m-kpi-v">
                                  {q.divinePrice >= 0.01 ? q.divinePrice.toFixed(2) : q.divinePrice.toFixed(4)}
                                </span>
                              </div>
                              <div class="m-kpi">
                                <span class="m-kpi-k">Хаосы</span>
                                <span class="m-kpi-v">
                                  {q.chaosPrice >= 1 ? q.chaosPrice.toFixed(1) : q.chaosPrice.toFixed(2)}
                                </span>
                              </div>
                              <div class="m-kpi">
                                <span class="m-kpi-k">Возвыш.</span>
                                <span class="m-kpi-v">
                                  {q.exaltedPrice >= 10 ? q.exaltedPrice.toFixed(0) : q.exaltedPrice.toFixed(2)}
                                </span>
                              </div>
                              <div class="m-kpi">
                                <span class="m-kpi-k">7д %</span>
                                <span
                                  class="m-kpi-v"
                                  classList={{
                                    "val-profit": q.change7dPct > 5,
                                    "val-loss": q.change7dPct < -5,
                                    "val-muted": Math.abs(q.change7dPct) <= 5
                                  }}
                                >
                                  {q.change7dPct !== 0 ? fmtPct(q.change7dPct) : "—"}
                                </span>
                              </div>
                            </div>
                            <Show when={q.isCoreCraft}>
                              <label class="m-cur-override">
                                <span>Своя цена (Бож.)</span>
                                <input
                                  class="ctrl-input ctrl-input-num"
                                  type="text"
                                  inputmode="decimal"
                                  placeholder={q.divinePrice.toFixed(2)}
                                  value={uiState.currencyOverrides[q.key] ?? ""}
                                  onChange={(e) => handleCurrencyOverride(q.key, e.currentTarget.value)}
                                />
                              </label>
                            </Show>
                          </div>
                        )}
                      </For>
                    </div>
                  </div>

                  <div class="table-scroll desktop-table-wrap">
                    <table class="ledger-table">
                      <thead>
                        <tr>
                          <SortTh column="ruName" state={uiState.currencySort} onToggle={(c) => setUiState("currencySort", toggleSort(uiState.currencySort, c, "asc"))}>
                            Валюта (официальное русское название)
                          </SortTh>
                          <SortTh column="categoryRu" state={uiState.currencySort} onToggle={(c) => setUiState("currencySort", toggleSort(uiState.currencySort, c, "asc"))}>
                            Категория
                          </SortTh>
                          <SortTh column="divinePrice" numeric state={uiState.currencySort} onToggle={(c) => setUiState("currencySort", toggleSort(uiState.currencySort, c, "desc"))}>
                            Божеств.
                          </SortTh>
                          <SortTh column="chaosPrice" numeric state={uiState.currencySort} onToggle={(c) => setUiState("currencySort", toggleSort(uiState.currencySort, c, "desc"))}>
                            Хаосы
                          </SortTh>
                          <SortTh column="exaltedPrice" numeric state={uiState.currencySort} onToggle={(c) => setUiState("currencySort", toggleSort(uiState.currencySort, c, "desc"))}>
                            Возвыш.
                          </SortTh>
                          <SortTh column="change7dPct" numeric state={uiState.currencySort} onToggle={(c) => setUiState("currencySort", toggleSort(uiState.currencySort, c, "desc"))}>
                            7д %
                          </SortTh>
                          <SortTh column="override" numeric state={uiState.currencySort} onToggle={(c) => setUiState("currencySort", toggleSort(uiState.currencySort, c, "desc"))}>
                            Своя цена (Бож.)
                          </SortTh>
                        </tr>
                      </thead>
                      <tbody>
                        <For each={filteredCurrencies()}>
                          {(q) => (
                            <tr>
                              <th scope="row">
                                {q.tierLabel ? `${q.tierLabel} ` : ""}
                                {q.ruName}
                                <Show when={q.minModLevel || q.noteRu}>
                                  <span class="row-sub">
                                    {q.minModLevel ? `Мин. ур. свойства: ${q.minModLevel}` : ""}
                                    {q.minModLevel && q.noteRu ? " • " : ""}
                                    {q.noteRu ?? ""}
                                  </span>
                                </Show>
                              </th>
                              <td class="val-muted">{q.categoryRu}</td>
                              <td data-number="">{q.divinePrice >= 0.01 ? q.divinePrice.toFixed(2) : q.divinePrice.toFixed(4)}</td>
                              <td data-number="">{q.chaosPrice >= 1 ? q.chaosPrice.toFixed(1) : q.chaosPrice.toFixed(2)}</td>
                              <td data-number="">{q.exaltedPrice >= 10 ? q.exaltedPrice.toFixed(0) : q.exaltedPrice.toFixed(2)}</td>
                              <td
                                data-number=""
                                classList={{
                                  "val-profit": q.change7dPct > 5,
                                  "val-loss": q.change7dPct < -5,
                                  "val-muted": Math.abs(q.change7dPct) <= 5
                                }}
                              >
                                {q.change7dPct !== 0 ? fmtPct(q.change7dPct) : "—"}
                              </td>
                              <td data-number="">
                                <Show when={q.isCoreCraft} fallback={<span class="val-muted">—</span>}>
                                  <input
                                    class="ctrl-input ctrl-input-num"
                                    type="text"
                                    inputmode="decimal"
                                    placeholder={q.divinePrice.toFixed(2)}
                                    value={uiState.currencyOverrides[q.key] ?? ""}
                                    onChange={(e) => handleCurrencyOverride(q.key, e.currentTarget.value)}
                                  />
                                </Show>
                              </td>
                            </tr>
                          )}
                        </For>
                      </tbody>
                    </table>
                  </div>
                </div>
              )}
            </Show>
          </Match>

          <Match when={uiState.activeTab === "traps"}>
            <Show when={data()}>
              {/* Mobile trap sort + cards (<= 767px) */}
              <div class="mobile-only-stack">
                <div class="mobile-sort-bar">
                  <label class="mobile-sort-label">
                    <span>Сортировка</span>
                    <select
                      class="ctrl-select mobile-sort-select"
                      value={uiState.trapSort.key}
                      onChange={(e) => {
                        const key = e.currentTarget.value as TrapSortKey;
                        const meta = TRAP_SORT_OPTIONS.find((o) => o.key === key);
                        setUiState("trapSort", { key, dir: meta?.defaultDir ?? "desc" });
                      }}
                    >
                      <For each={TRAP_SORT_OPTIONS}>
                        {(opt) => <option value={opt.key}>{opt.label}</option>}
                      </For>
                    </select>
                  </label>
                  <button
                    type="button"
                    class="btn mobile-dir-btn"
                    aria-label="Сменить направление сортировки"
                    onClick={() =>
                      setUiState("trapSort", {
                        key: uiState.trapSort.key,
                        dir: uiState.trapSort.dir === "desc" ? "asc" : "desc"
                      })
                    }
                  >
                    {uiState.trapSort.dir === "desc" ? "↓ Убыв." : "↑ Возр."}
                  </button>
                </div>

                <div class="mobile-card-list">
                  <For
                    each={sortedTraps()}
                    fallback={
                      <div class="panel mobile-empty">
                        По текущим курсам и ценам рынка убыточных ловушек не обнаружено.
                      </div>
                    }
                  >
                    {(trap) => (
                      <article
                        class="panel m-card"
                        onClick={() => {
                          setUiState("selectedCraftId", trap.craftId);
                          setUiState("onlyProfitable", false);
                          setUiState("onlyFitsBank", false);
                          setUiState("slotFilter", "Все слоты");
                          setUiState("activeTab", "crafts");
                          setMobileInspectorOpen(true);
                        }}
                      >
                        <div class="m-card-head">
                          <div class="m-card-title-col">
                            <div class="m-card-title">{trap.nameRu}</div>
                            <div class="m-card-badges">
                              <span class={trap.isLive ? "badge badge-live" : "badge badge-est"}>
                                {trap.isLive ? "МВ онлайн" : "оценка"}
                              </span>
                              <span class="m-slot-tag">{trap.slotRu}</span>
                            </div>
                          </div>
                          <div
                            class="m-card-margin"
                            classList={{
                              "val-loss": trap.netMarginDiv <= 0,
                              "val-profit": trap.netMarginDiv > 0
                            }}
                          >
                            {fmtSignedDiv(trap.netMarginDiv)}
                            <span class="m-card-roi">{fmtPct(trap.roiPct)}</span>
                          </div>
                        </div>
                        <div class="m-kpi-row m-kpi-3">
                          <div class="m-kpi">
                            <span class="m-kpi-k">Мин. цена МВ</span>
                            <span class="m-kpi-v val-loss">{trap.floorTextRu}</span>
                          </div>
                          <div class="m-kpi">
                            <span class="m-kpi-k">Затраты EV</span>
                            <span class="m-kpi-v">{fmtDiv(trap.estCraftDiv)}</span>
                          </div>
                          <div class="m-kpi">
                            <span class="m-kpi-k">Лотов МВ</span>
                            <span class="m-kpi-v val-muted">{trap.listingsIB.toLocaleString("ru-RU")}</span>
                          </div>
                        </div>
                        <div class="m-trap-reason">
                          <div>{trap.reasonRu}</div>
                          <div class="row-sub">{trap.breakEvenRu}</div>
                        </div>
                        <div class="m-card-foot">
                          <Show when={trap.sellTradeUrl} fallback={<span />}>
                            {(url) => (
                              <a
                                class="trade-link"
                                href={url()}
                                target="_blank"
                                rel="noopener noreferrer"
                                onClick={(e) => e.stopPropagation()}
                              >
                                Trade2 ↗
                              </a>
                            )}
                          </Show>
                          <span class="m-open-cue">Открыть крафт →</span>
                        </div>
                      </article>
                    )}
                  </For>
                </div>
              </div>

              <div class="panel table-scroll desktop-table-wrap">
                <table class="ledger-table">
                  <caption>
                    Рассчитывается динамически из Монте-Карло EV и цен рынка (без хардкода). Нажмите любую строку, чтобы открыть смету и проверить крафт.
                  </caption>
                  <thead>
                    <tr>
                      <SortTh column="nameRu" state={uiState.trapSort} onToggle={(c) => setUiState("trapSort", toggleSort(uiState.trapSort, c, "asc"))}>
                        Предмет и слот
                      </SortTh>
                      <SortTh column="floorDiv" numeric state={uiState.trapSort} onToggle={(c) => setUiState("trapSort", toggleSort(uiState.trapSort, c, "desc"))}>
                        Мин. цена МВ
                      </SortTh>
                      <SortTh column="estCraftDiv" numeric state={uiState.trapSort} onToggle={(c) => setUiState("trapSort", toggleSort(uiState.trapSort, c, "desc"))}>
                        Затраты EV
                      </SortTh>
                      <SortTh column="netMarginDiv" numeric state={uiState.trapSort} onToggle={(c) => setUiState("trapSort", toggleSort(uiState.trapSort, c, "asc"))}>
                        Маржа / Убыток
                      </SortTh>
                      <SortTh column="listingsIB" numeric state={uiState.trapSort} onToggle={(c) => setUiState("trapSort", toggleSort(uiState.trapSort, c, "desc"))}>
                        Лотов МВ
                      </SortTh>
                      <SortTh column="reasonRu" state={uiState.trapSort} onToggle={(c) => setUiState("trapSort", toggleSort(uiState.trapSort, c, "asc"))}>
                        Расчёт причины и порог окупаемости
                      </SortTh>
                    </tr>
                  </thead>
                  <tbody>
                    <For
                      each={sortedTraps()}
                      fallback={
                        <tr>
                          <td colspan="6" style={{ padding: "1.2rem", color: "var(--muted)" }}>
                            По текущим курсам и ценам рынка убыточных ловушек не обнаружено.
                          </td>
                        </tr>
                      }
                    >
                      {(trap) => (
                        <tr
                          tabindex="0"
                          onClick={() => {
                            setUiState("selectedCraftId", trap.craftId);
                            setUiState("onlyProfitable", false);
                            setUiState("onlyFitsBank", false);
                            setUiState("slotFilter", "Все слоты");
                            setUiState("activeTab", "crafts");
                          }}
                        >
                          <th scope="row">
                            {trap.nameRu}
                            <span class={trap.isLive ? "badge badge-live" : "badge badge-est"}>
                              {trap.isLive ? "МВ онлайн" : "оценка"}
                            </span>
                            <Show when={trap.sellTradeUrl}>
                              {(url) => (
                                <a
                                  class="trade-link"
                                  href={url()}
                                  target="_blank"
                                  rel="noopener noreferrer"
                                  onClick={(e) => e.stopPropagation()}
                                >
                                  Trade2 ↗
                                </a>
                              )}
                            </Show>
                            <span class="row-sub">{trap.slotRu}</span>
                          </th>
                          <td data-number="" class="val-loss">{trap.floorTextRu}</td>
                          <td data-number="">{fmtDiv(trap.estCraftDiv)}</td>
                          <td
                            data-number=""
                            classList={{
                              "val-loss": trap.netMarginDiv <= 0,
                              "val-profit": trap.netMarginDiv > 0
                            }}
                          >
                            {fmtSignedDiv(trap.netMarginDiv)} ({fmtPct(trap.roiPct)})
                          </td>
                          <td data-number="" class="val-muted">{trap.listingsIB.toLocaleString("ru-RU")}</td>
                          <td>
                            {trap.reasonRu}
                            <span class="row-sub">{trap.breakEvenRu}</span>
                          </td>
                        </tr>
                      )}
                    </For>
                  </tbody>
                </table>
              </div>
            </Show>
          </Match>

          <Match when={uiState.activeTab === "settings"}>
            <div class="panel settings-card">
              <h2 class="subhead" style={{ "font-size": "1.05rem" }}>
                Подключение живого Мгновенного выкупа (pathofexile.com/api/trade2)
              </h2>
              <p style={{ margin: 0, color: "var(--muted)", "font-size": "0.9rem" }}>
                Курсы валют, предзнаменований, сущностей, костей, кузнечных меток и сплавов обновляются
                автоматически с <strong>poe.ninja</strong> без авторизации. Для автоматического опроса лотов
                Мгновенного выкупа (<code>status = securable</code>, группировка по аккаунту) напрямую с
                официального трейда GGG вы можете указать свой <code>POESESSID</code> — он хранится только в
                оперативной памяти локального Go-сервера и не записывается в репозиторий.
              </p>
              <form onSubmit={handleSaveSession} style={{ display: "flex", "flex-direction": "column", gap: "0.65rem" }}>
                <div class="field">
                  <label for="poesessid-in">
                    POESESSID (статус: {data()?.hasPoeSessId ? "подключён" : "не задан — используется верифицированный срез + ручная правка"})
                  </label>
                  <input
                    id="poesessid-in"
                    type="password"
                    placeholder="Вставьте значение cookie POESESSID…"
                    value={poeSessInput()}
                    onInput={(e) => setPoeSessInput(e.currentTarget.value)}
                  />
                </div>
                <div style={{ display: "flex", gap: "0.6rem", "align-items": "center" }}>
                  <button type="submit" class="btn btn-primary">
                    Сохранить в памяти сервера
                  </button>
                  <Show when={sessSavedMsg()}>
                    <span class="status-note">{sessSavedMsg()}</span>
                  </Show>
                </div>
              </form>
            </div>
          </Match>
        </Switch>
      </div>

      {/* Fixed thumb-friendly bottom tab bar for phone viewports (<= 767px) */}
      <nav class="mobile-bottom-nav" aria-label="Мобильная навигация">
        <button
          type="button"
          class="m-nav-btn"
          classList={{ active: uiState.activeTab === "crafts" }}
          onClick={() => {
            setMobileInspectorOpen(false);
            setUiState("activeTab", "crafts");
          }}
        >
          <span class="m-nav-label">Крафты</span>
          <span class="m-nav-count">{data()?.crafts.length ?? 0}</span>
        </button>
        <button
          type="button"
          class="m-nav-btn"
          classList={{ active: uiState.activeTab === "currencies" }}
          onClick={() => {
            setMobileInspectorOpen(false);
            setUiState("activeTab", "currencies");
          }}
        >
          <span class="m-nav-label">Валюты</span>
          <span class="m-nav-count">{data()?.currencies.length ?? 0}</span>
        </button>
        <button
          type="button"
          class="m-nav-btn"
          classList={{ active: uiState.activeTab === "traps" }}
          onClick={() => {
            setMobileInspectorOpen(false);
            setUiState("activeTab", "traps");
          }}
        >
          <span class="m-nav-label">Ловушки</span>
          <span class="m-nav-count">{data()?.marketTraps.length ?? 0}</span>
        </button>
        <button
          type="button"
          class="m-nav-btn"
          classList={{ active: uiState.activeTab === "settings" }}
          onClick={() => {
            setMobileInspectorOpen(false);
            setUiState("activeTab", "settings");
          }}
        >
          <span class="m-nav-label">Trade2</span>
          <span class="m-nav-count">{data()?.hasPoeSessId ? "онл." : "—"}</span>
        </button>
      </nav>
    </main>
  );
}
