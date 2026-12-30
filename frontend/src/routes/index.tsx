import { For, Match, Show, Switch, createEffect, createMemo, createResource, createSignal } from "solid-js";
import { CraftInspector } from "~/components/CraftInspector";
import { SortState, SortTh, compareText, toggleSort } from "~/components/SortTh";
import {
  DashboardResponse,
  FloorOverride,
  fetchDashboard,
  fmtDiv,
  fmtPct,
  fmtSignedDiv,
  fmtSmartPrice,
  fmtTime,
  refreshTradeFloor,
  runSimulation,
  saveTradeConfig
} from "~/lib/api";

type ActiveTab = "crafts" | "currencies" | "traps" | "settings";
type CraftSortKey = "name" | "margin" | "ev" | "sellFloor" | "roi" | "bank" | "base" | "listings";
type CurrencySortKey = "ruName" | "categoryRu" | "divinePrice" | "chaosPrice" | "exaltedPrice" | "change7dPct" | "override";
type TrapSortKey = "nameRu" | "floorDiv" | "estCraftDiv" | "listingsIB" | "reasonRu";

export default function Home() {
  const [league, setLeague] = createSignal("Conquerors of Wraeclast");
  const [trials, setTrials] = createSignal(4000);
  const [bankroll, setBankroll] = createSignal(0);
  const [onlyFitsBank, setOnlyFitsBank] = createSignal(false);
  const [activeTab, setActiveTab] = createSignal<ActiveTab>("crafts");
  const [selectedCraftId, setSelectedCraftId] = createSignal("");

  // Local state that holds the latest dashboard (initial SSR/fetch or POST /api/simulate result).
  const [liveData, setLiveData] = createSignal<DashboardResponse | null>(null);
  const [busy, setBusy] = createSignal(false);
  const [tradeBusy, setTradeBusy] = createSignal(false);
  const [tradeError, setTradeError] = createSignal("");
  const [globalError, setGlobalError] = createSignal("");

  // Overrides for "what-if" Monte Carlo simulation
  const [floorOverrides, setFloorOverrides] = createSignal<Record<string, FloorOverride>>({});
  const [currencyOverrides, setCurrencyOverrides] = createSignal<Record<string, number>>({});

  // Currency ledger filters
  const [curSearch, setCurSearch] = createSignal("");
  const [curCategory, setCurCategory] = createSignal("Все");

  // Column sort state per table
  const [craftSort, setCraftSort] = createSignal<SortState<CraftSortKey>>({ key: "margin", dir: "desc" });
  const [currencySort, setCurrencySort] = createSignal<SortState<CurrencySortKey>>({ key: "divinePrice", dir: "desc" });
  const [trapSort, setTrapSort] = createSignal<SortState<TrapSortKey>>({ key: "listingsIB", dir: "desc" });

  // Trade2 settings
  const [poeSessInput, setPoeSessInput] = createSignal("");
  const [sessSavedMsg, setSessSavedMsg] = createSignal("");

  const [initialData, { refetch }] = createResource(
    () => ({ league: league(), trials: trials(), bankroll: bankroll() }),
    async (src) => fetchDashboard({ league: src.league, trials: src.trials, bankroll: src.bankroll })
  );

  createEffect(() => {
    const loaded = initialData();
    if (loaded) {
      setLiveData(loaded);
      if (loaded.crafts.length > 0 && !loaded.crafts.some((c) => c.id === selectedCraftId())) {
        setSelectedCraftId(loaded.crafts[0].id);
      }
    }
  });

  const data = createMemo(() => liveData() ?? initialData() ?? null);

  const visibleCrafts = createMemo(() => {
    const d = data();
    if (!d) return [];
    const base = onlyFitsBank() && bankroll() > 0 ? d.crafts.filter((c) => c.fitsBankroll) : d.crafts;
    const { key, dir } = craftSort();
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
    const { key, dir } = trapSort();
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
    return list.find((c) => c.id === selectedCraftId()) ?? list[0];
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
    const q = curSearch().trim().toLowerCase();
    const cat = curCategory();
    const filtered = d.currencies.filter((c) => {
      if (cat !== "Все" && c.categoryRu !== cat) return false;
      if (!q) return true;
      return c.ruName.toLowerCase().includes(q) || c.ninjaName.toLowerCase().includes(q);
    });
    const { key, dir } = currencySort();
    const mult = dir === "asc" ? 1 : -1;
    const ov = currencyOverrides();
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
        league: league(),
        trials: trials(),
        bankroll: bankroll(),
        refresh: true
      });
      setLiveData(fresh);
    } catch (err) {
      setGlobalError(err instanceof Error ? err.message : "Не удалось обновить курсы");
    } finally {
      setBusy(false);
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
        league: league(),
        trials: trials(),
        bankrollDiv: bankroll(),
        floorOverrides: nextFloors,
        currencyOverrides: nextCurrencies,
        persistFloors
      });
      setLiveData(res);
    } catch (err) {
      setGlobalError(err instanceof Error ? err.message : "Ошибка пересчёта");
    } finally {
      setBusy(false);
    }
  }

  async function handleFloorOverride(craftId: string, ov: FloorOverride) {
    const next = { ...floorOverrides(), [craftId]: ov };
    setFloorOverrides(next);
    await triggerSimulation(next, currencyOverrides(), true);
  }

  async function handleCurrencyOverride(key: string, valStr: string) {
    const n = Number(valStr.replace(",", "."));
    const next = { ...currencyOverrides() };
    if (!Number.isFinite(n) || n <= 0) {
      delete next[key];
    } else {
      next[key] = n;
    }
    setCurrencyOverrides(next);
    await triggerSimulation(floorOverrides(), next, false);
  }

  async function handleRefreshTrade(craftId: string) {
    setTradeBusy(true);
    setTradeError("");
    try {
      const res = await refreshTradeFloor({
        league: league(),
        craftId,
        poesessid: poeSessInput().trim() || undefined
      });
      if (res.error) {
        setTradeError(res.error);
      } else {
        await triggerSimulation(floorOverrides(), currencyOverrides(), false);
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
      setSelectedCraftId(craftId);
    } else if (e.key === "ArrowDown" && idx + 1 < list.length) {
      e.preventDefault();
      setSelectedCraftId(list[idx + 1].id);
    } else if (e.key === "ArrowUp" && idx > 0) {
      e.preventDefault();
      setSelectedCraftId(list[idx - 1].id);
    }
  }

  return (
    <main class="ts-ledger-room">
      <h1 class="title">Калькулятор маржи крафта PoE 2</h1>

      {/* Shared controls in one row */}
      <div class="tools">
        <label class="ctrl">
          <span>Лига</span>
          <select
            class="ctrl-select"
            value={league()}
            onChange={(e) => setLeague(e.currentTarget.value)}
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
            value={bankroll() || ""}
            onInput={(e) => {
              const v = Number(e.currentTarget.value);
              setBankroll(Number.isFinite(v) && v > 0 ? v : 0);
            }}
          />
        </label>

        <label class="ctrl">
          <span>Итераций</span>
          <select
            class="ctrl-select"
            value={String(trials())}
            onChange={(e) => setTrials(Number(e.currentTarget.value))}
          >
            <option value="2000" selected={trials() === 2000}>2 000</option>
            <option value="4000" selected={trials() === 4000}>4 000</option>
            <option value="10000" selected={trials() === 10000}>10 000</option>
          </select>
        </label>

        <button
          type="button"
          class="btn btn-primary"
          disabled={busy()}
          onClick={triggerLiveRefresh}
        >
          {busy() ? "Обновление…" : "Обновить курсы"}
        </button>
      </div>

      {/* View switcher + bankroll toggle */}
      <div class="nav-row">
        <div class="view-tabs" role="tablist" aria-label="Разделы калькулятора">
          <button
            type="button"
            role="tab"
            aria-selected={activeTab() === "crafts"}
            class="view-tab"
            classList={{ active: activeTab() === "crafts" }}
            onClick={() => setActiveTab("crafts")}
          >
            Рейтинг крафтов ({data()?.crafts.length ?? 0})
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={activeTab() === "currencies"}
            class="view-tab"
            classList={{ active: activeTab() === "currencies" }}
            onClick={() => setActiveTab("currencies")}
          >
            Биржа валют ({data()?.currencies.length ?? 0})
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={activeTab() === "traps"}
            class="view-tab"
            classList={{ active: activeTab() === "traps" }}
            onClick={() => setActiveTab("traps")}
          >
            Ловушки рынка ({data()?.marketTraps.length ?? 0})
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={activeTab() === "settings"}
            class="view-tab"
            classList={{ active: activeTab() === "settings" }}
            onClick={() => setActiveTab("settings")}
          >
            Настройки Trade2
          </button>
        </div>

        <Show when={activeTab() === "crafts" && bankroll() > 0}>
          <label class="ctrl" style={{ cursor: "pointer" }}>
            <input
              type="checkbox"
              checked={onlyFitsBank()}
              onChange={(e) => setOnlyFitsBank(e.currentTarget.checked)}
            />
            <span>Скрывать крафты выше банка P90 ({bankroll()} Бож.)</span>
          </label>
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
                Показано: <strong>{visibleCrafts().length} из {d().crafts.length}</strong> крафтов
              </span>
              <span class="scope-item">
                Монте-Карло: <strong>{d().trials.toLocaleString("ru-RU")} траев за {d().simDurationMs} мс</strong>
              </span>
              <span class="scope-item">
                {d().sourceNoteRu} • {fmtTime(d().updatedAt)}
              </span>
            </>
          )}
        </Show>
        <Show when={globalError()}>
          <span class="scope-warn">{globalError()}</span>
        </Show>
      </div>

      {/* Main Workspace */}
      <div class="work">
        <Switch>
          <Match when={activeTab() === "crafts"}>
            <Show
              when={data()}
              fallback={<div class="panel" style={{ padding: "1.2rem" }}>Запуск симулятора Монте-Карло…</div>}
            >
              {(d) => (
                <div class="split-workspace">
                  <div class="panel table-scroll">
                    <table class="ledger-table">
                      <caption>
                        Нажмите заголовок любого столбца для сортировки. Нажмите строку для просмотра сметы, шагов и ручной правки цен.
                      </caption>
                      <thead>
                        <tr>
                          <SortTh column="name" state={craftSort()} onToggle={(c) => setCraftSort((s) => toggleSort(s, c, "asc"))}>
                            Предмет и оптимальная стратегия
                          </SortTh>
                          <SortTh column="margin" numeric state={craftSort()} onToggle={(c) => setCraftSort((s) => toggleSort(s, c, "desc"))}>
                            Чистая маржа
                          </SortTh>
                          <SortTh column="ev" numeric state={craftSort()} onToggle={(c) => setCraftSort((s) => toggleSort(s, c, "asc"))}>
                            Затраты EV
                          </SortTh>
                          <SortTh column="sellFloor" numeric state={craftSort()} onToggle={(c) => setCraftSort((s) => toggleSort(s, c, "desc"))}>
                            Мин. цена
                          </SortTh>
                          <SortTh column="roi" numeric state={craftSort()} onToggle={(c) => setCraftSort((s) => toggleSort(s, c, "desc"))}>
                            ROI
                          </SortTh>
                          <SortTh column="bank" numeric state={craftSort()} onToggle={(c) => setCraftSort((s) => toggleSort(s, c, "asc"))}>
                            Банк P90
                          </SortTh>
                          <SortTh column="base" numeric state={craftSort()} onToggle={(c) => setCraftSort((s) => toggleSort(s, c, "asc"))}>
                            База (МВ)
                          </SortTh>
                          <SortTh column="listings" numeric state={craftSort()} onToggle={(c) => setCraftSort((s) => toggleSort(s, c, "desc"))}>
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
                                Нет крафтов, укладывающихся в банк P90 ({bankroll()} Бож.). Снимите фильтр или увеличьте банк.
                              </td>
                            </tr>
                          }
                        >
                          {(item, idx) => (
                            <tr
                              tabindex="0"
                              classList={{
                                selected: selectedCraft()?.id === item.id,
                                "over-bank": bankroll() > 0 && !item.fitsBankroll
                              }}
                              onClick={() => {
                                setSelectedCraftId(item.id);
                                setTradeError("");
                              }}
                              onKeyDown={(e) => handleRowKeyDown(item.id, idx(), e)}
                            >
                              <th scope="row">
                                #{item.rank} {item.nameRu}
                                <span class="row-sub">
                                  {item.best.baseModeRu} • спрос ~{item.metaDemandPct.toFixed(0)}% меты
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
                    )}
                  </Show>
                </div>
              )}
            </Show>
          </Match>

          <Match when={activeTab() === "currencies"}>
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
                        value={curSearch()}
                        onInput={(e) => setCurSearch(e.currentTarget.value)}
                      />
                    </label>
                    <label class="ctrl">
                      <span>Категория</span>
                      <select
                        class="ctrl-select"
                        value={curCategory()}
                        onChange={(e) => setCurCategory(e.currentTarget.value)}
                      >
                        <For each={currencyCategories()}>
                          {(cat) => <option value={cat}>{cat}</option>}
                        </For>
                      </select>
                    </label>
                    <span class="status-note">
                      Изменение цены в колонке «Своя цена (Бож.)» мгновенно пересчитывает Монте-Карло для всех крафтов.
                    </span>
                  </div>
                  <div class="table-scroll">
                    <table class="ledger-table">
                      <thead>
                        <tr>
                          <SortTh column="ruName" state={currencySort()} onToggle={(c) => setCurrencySort((s) => toggleSort(s, c, "asc"))}>
                            Валюта (официальное русское название)
                          </SortTh>
                          <SortTh column="categoryRu" state={currencySort()} onToggle={(c) => setCurrencySort((s) => toggleSort(s, c, "asc"))}>
                            Категория
                          </SortTh>
                          <SortTh column="divinePrice" numeric state={currencySort()} onToggle={(c) => setCurrencySort((s) => toggleSort(s, c, "desc"))}>
                            Божеств.
                          </SortTh>
                          <SortTh column="chaosPrice" numeric state={currencySort()} onToggle={(c) => setCurrencySort((s) => toggleSort(s, c, "desc"))}>
                            Хаосы
                          </SortTh>
                          <SortTh column="exaltedPrice" numeric state={currencySort()} onToggle={(c) => setCurrencySort((s) => toggleSort(s, c, "desc"))}>
                            Возвыш.
                          </SortTh>
                          <SortTh column="change7dPct" numeric state={currencySort()} onToggle={(c) => setCurrencySort((s) => toggleSort(s, c, "desc"))}>
                            7д %
                          </SortTh>
                          <SortTh column="override" numeric state={currencySort()} onToggle={(c) => setCurrencySort((s) => toggleSort(s, c, "desc"))}>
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
                                <input
                                  class="ctrl-input ctrl-input-num"
                                  type="text"
                                  inputmode="decimal"
                                  placeholder={q.divinePrice.toFixed(2)}
                                  value={currencyOverrides()[q.key] ?? ""}
                                  onChange={(e) => handleCurrencyOverride(q.key, e.currentTarget.value)}
                                />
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

          <Match when={activeTab() === "traps"}>
            <Show when={data()}>
              {(d) => (
                <div class="panel table-scroll">
                  <table class="ledger-table">
                    <caption>
                      Проверенные ловушки рынка по Мгновенному выкупу: крафты, где себестоимость выше минимальной цены продажи из-за перенасыщения.
                    </caption>
                    <thead>
                      <tr>
                        <SortTh column="nameRu" state={trapSort()} onToggle={(c) => setTrapSort((s) => toggleSort(s, c, "asc"))}>
                          Предмет и сегмент
                        </SortTh>
                        <SortTh column="floorDiv" numeric state={trapSort()} onToggle={(c) => setTrapSort((s) => toggleSort(s, c, "desc"))}>
                          Мин. цена МВ
                        </SortTh>
                        <SortTh column="estCraftDiv" numeric state={trapSort()} onToggle={(c) => setTrapSort((s) => toggleSort(s, c, "desc"))}>
                          Оценка крафта
                        </SortTh>
                        <SortTh column="listingsIB" numeric state={trapSort()} onToggle={(c) => setTrapSort((s) => toggleSort(s, c, "desc"))}>
                          Лотов МВ
                        </SortTh>
                        <SortTh column="reasonRu" state={trapSort()} onToggle={(c) => setTrapSort((s) => toggleSort(s, c, "asc"))}>
                          Почему убыточно и где порог окупаемости
                        </SortTh>
                      </tr>
                    </thead>
                    <tbody>
                      <For each={sortedTraps()}>
                        {(trap) => (
                          <tr>
                            <th scope="row">{trap.nameRu}</th>
                            <td data-number="" class="val-loss">{trap.floorTextRu}</td>
                            <td data-number="">~{trap.estCraftDiv.toFixed(1)} Бож.</td>
                            <td data-number="" class="val-muted">{trap.listingsIB.toLocaleString("ru-RU")}</td>
                            <td>
                              {trap.reasonRu}
                              <span class="row-sub">Порог окупаемости: {trap.breakEvenRu}</span>
                            </td>
                          </tr>
                        )}
                      </For>
                    </tbody>
                  </table>
                </div>
              )}
            </Show>
          </Match>

          <Match when={activeTab() === "settings"}>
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
    </main>
  );
}
