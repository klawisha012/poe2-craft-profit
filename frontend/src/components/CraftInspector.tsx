import { Component, For, Show, createEffect, createMemo, createSignal } from "solid-js";
import { SortState, SortTh, compareText, toggleSort } from "~/components/SortTh";
import {
  CraftEvaluation,
  FloorOverride,
  VariantSimResult,
  fmtDiv,
  fmtPct,
  fmtSignedDiv,
  fmtSmartPrice,
  fmtTime
} from "~/lib/api";

interface CraftInspectorProps {
  craft: CraftEvaluation;
  divToChaos: number;
  divToExalted: number;
  simBusy: boolean;
  tradeBusy: boolean;
  tradeError: string;
  onApplyOverride: (craftId: string, ov: FloorOverride) => void;
  onRefreshTrade: (craftId: string) => void;
}

type BreakdownSortKey = "ruName" | "avgQty" | "unitDiv" | "avgCostDiv";

export const CraftInspector: Component<CraftInspectorProps> = (props) => {
  const [selectedVariantId, setSelectedVariantId] = createSignal<string>(props.craft.best.variantId);
  const [breakdownSort, setBreakdownSort] = createSignal<SortState<BreakdownSortKey>>({
    key: "avgCostDiv",
    dir: "desc"
  });
  const [whiteInput, setWhiteInput] = createSignal(String(props.craft.floor.whiteBaseDiv));
  const [prepInput, setPrepInput] = createSignal(String(props.craft.floor.prepBaseDiv));
  const [sellFloorInput, setSellFloorInput] = createSignal(String(props.craft.floor.sellFloorDiv));
  const [sellHighInput, setSellHighInput] = createSignal(String(props.craft.floor.sellHighDiv));
  const [copied, setCopied] = createSignal(false);

  // Sync draft editor fields whenever the selected craft or its floor updates.
  createEffect(() => {
    const c = props.craft;
    setSelectedVariantId(c.best.variantId);
    setWhiteInput(String(c.floor.whiteBaseDiv));
    setPrepInput(String(c.floor.prepBaseDiv));
    setSellFloorInput(String(c.floor.sellFloorDiv));
    setSellHighInput(String(c.floor.sellHighDiv));
    setCopied(false);
  });

  const activeVariant = createMemo<VariantSimResult>(() => {
    const id = selectedVariantId();
    return props.craft.variants.find((v) => v.variantId === id) ?? props.craft.best;
  });

  const grossBreakdownTotal = createMemo(() =>
    activeVariant().breakdown.reduce((acc, row) => acc + row.avgCostDiv, 0)
  );

  const sortedBreakdown = createMemo(() => {
    const { key, dir } = breakdownSort();
    const mult = dir === "asc" ? 1 : -1;
    return [...activeVariant().breakdown].sort((a, b) => {
      let diff = 0;
      switch (key) {
        case "ruName":
          diff = compareText(a.ruName, b.ruName);
          break;
        case "avgQty":
          diff = a.avgQty - b.avgQty;
          break;
        case "unitDiv":
          diff = a.unitDiv - b.unitDiv;
          break;
        case "avgCostDiv":
          diff = a.avgCostDiv - b.avgCostDiv;
          break;
      }
      return diff * mult;
    });
  });

  function submitOverrides(e: Event) {
    e.preventDefault();
    const parseNum = (s: string) => {
      const n = Number(s.replace(",", "."));
      return Number.isFinite(n) && n >= 0 ? n : undefined;
    };
    props.onApplyOverride(props.craft.id, {
      whiteBaseDiv: parseNum(whiteInput()),
      prepBaseDiv: parseNum(prepInput()),
      sellFloorDiv: parseNum(sellFloorInput()),
      sellHighDiv: parseNum(sellHighInput())
    });
  }

  async function copyFilter() {
    if (typeof navigator === "undefined" || !navigator.clipboard) return;
    try {
      await navigator.clipboard.writeText(props.craft.sellFilterHint);
      setCopied(true);
      setTimeout(() => setCopied(false), 1800);
    } catch {
      // Clipboard blocked in non-secure context; user can select text directly.
    }
  }

  return (
    <aside class="panel inspector" aria-label="Инспектор выбранного крафта">
      <div class="insp-head">
        <div class="insp-title">
          #{props.craft.rank}. {props.craft.nameRu}
        </div>
        <div class="insp-sub">{props.craft.metaArchetypesRu}</div>
        <div class="insp-sub">
          Базы: {props.craft.basesRu} • Цель: {props.craft.targetSpecRu}
        </div>
      </div>

      {/* Key simulation outcomes paired with units at reading size */}
      <div class="metric-grid">
        <div class="metric-cell">
          <span class="metric-label">Чистая маржа (по мин. цене)</span>
          <span
            class="metric-value"
            classList={{
              "val-profit": activeVariant().netMarginFloorDiv > 0,
              "val-loss": activeVariant().netMarginFloorDiv <= 0
            }}
          >
            {fmtSignedDiv(activeVariant().netMarginFloorDiv)}
          </span>
        </div>
        <div class="metric-cell">
          <span class="metric-label">Средние затраты (EV)</span>
          <span class="metric-value">{fmtDiv(activeVariant().meanNetCostDiv)}</span>
        </div>
        <div class="metric-cell">
          <span class="metric-label">Медиана P50 / Риск P90</span>
          <span class="metric-value">
            {activeVariant().medianCostDiv.toFixed(1)} / {activeVariant().p90CostDiv.toFixed(1)} Бож.
          </span>
        </div>
        <div class="metric-cell">
          <span class="metric-label">Окупаемость (ROI)</span>
          <span
            class="metric-value"
            classList={{
              "val-profit": activeVariant().roiFloorPct > 0,
              "val-loss": activeVariant().roiFloorPct <= 0
            }}
          >
            {fmtPct(activeVariant().roiFloorPct)}…{fmtPct(activeVariant().roiHighPct)}
          </span>
        </div>
        <div class="metric-cell">
          <span class="metric-label">Рекомендуемый банк</span>
          <span class="metric-value">{activeVariant().recommendedBankDiv.toFixed(0)} Бож.</span>
        </div>
        <div class="metric-cell">
          <span class="metric-label">Побочные продажи / с 1 базы</span>
          <span class="metric-value">
            +{activeVariant().meanExitRevenueDiv.toFixed(1)} Бож. • {activeVariant().successPerBasePct.toFixed(0)}%
          </span>
        </div>
      </div>

      {/* Inline floor editor (Proof pattern: edit prices right beside their Monte Carlo effect) */}
      <form class="editor-grid" onSubmit={submitOverrides}>
        <div class="field">
          <label for="f-white">Белая база (Бож.) — {fmtSmartPrice(props.craft.floor.whiteBaseDiv, props.divToChaos, props.divToExalted)}</label>
          <input
            id="f-white"
            type="text"
            inputmode="decimal"
            value={whiteInput()}
            onInput={(e) => setWhiteInput(e.currentTarget.value)}
          />
        </div>
        <div class="field">
          <label for="f-prep">Заготовка (Бож.) — {fmtSmartPrice(props.craft.floor.prepBaseDiv, props.divToChaos, props.divToExalted)}</label>
          <input
            id="f-prep"
            type="text"
            inputmode="decimal"
            value={prepInput()}
            onInput={(e) => setPrepInput(e.currentTarget.value)}
          />
        </div>
        <div class="field">
          <label for="f-sell-low">Мин. цена продажи МВ (Бож.)</label>
          <input
            id="f-sell-low"
            type="text"
            inputmode="decimal"
            value={sellFloorInput()}
            onInput={(e) => setSellFloorInput(e.currentTarget.value)}
          />
        </div>
        <div class="field">
          <label for="f-sell-high">Верхняя цена продажи (Бож.)</label>
          <input
            id="f-sell-high"
            type="text"
            inputmode="decimal"
            value={sellHighInput()}
            onInput={(e) => setSellHighInput(e.currentTarget.value)}
          />
        </div>
        <div class="editor-actions">
          <span class="status-note">
            Источник цен: {props.craft.floor.source} ({props.craft.floor.listingsIB} лотов МВ, {fmtTime(props.craft.floor.updatedAt)})
          </span>
          <div style={{ display: "flex", gap: "0.45rem", "flex-wrap": "wrap" }}>
            <button type="submit" class="btn btn-primary btn-quiet" disabled={props.simBusy}>
              {props.simBusy ? "Считаю…" : "Пересчитать Монте-Карло"}
            </button>
            <button
              type="button"
              class="btn btn-quiet"
              disabled={props.tradeBusy}
              onClick={() => props.onRefreshTrade(props.craft.id)}
            >
              {props.tradeBusy ? "Запрос Trade2…" : "Обновить МВ с Trade2"}
            </button>
          </div>
        </div>
      </form>

      <Show when={props.tradeError}>
        <div class="status-err" role="alert">
          {props.tradeError}
        </div>
      </Show>

      {/* Automatic strategy comparison (Craft of Exile without manual clicking) */}
      <div>
        <h3 class="subhead">Автосравнение стратегий ({activeVariant().trials.toLocaleString("ru-RU")} итераций Монте-Карло)</h3>
        <div class="variant-list">
          <For each={props.craft.variants}>
            {(v) => (
              <button
                type="button"
                class="variant-btn"
                classList={{ active: activeVariant().variantId === v.variantId }}
                onClick={() => setSelectedVariantId(v.variantId)}
              >
                <div class="variant-row">
                  <span>
                    {v.isWinner ? "Оптимально: " : ""}
                    {v.nameRu}
                  </span>
                  <span classList={{ "val-profit": v.netMarginFloorDiv > 0, "val-loss": v.netMarginFloorDiv <= 0 }}>
                    {fmtSignedDiv(v.netMarginFloorDiv)}
                  </span>
                </div>
                <div class="variant-meta">
                  <span>База: {v.baseModeRu}</span>
                  <span>Ср. затраты: {fmtDiv(v.meanNetCostDiv)}</span>
                  <span>Риск P90: {v.p90CostDiv.toFixed(1)} Бож.</span>
                  <span>ROI: {fmtPct(v.roiFloorPct)}</span>
                </div>
              </button>
            )}
          </For>
        </div>
      </div>

      {/* Exact Russian currency breakdown reconciling to Gross EV */}
      <div>
        <h3 class="subhead">Расход валют по симуляции (на 1 готовый предмет)</h3>
        <table class="mini-table">
          <thead>
            <tr>
              <SortTh column="ruName" state={breakdownSort()} onToggle={(c) => setBreakdownSort((s) => toggleSort(s, c, "asc"))}>
                Валюта / База
              </SortTh>
              <SortTh column="avgQty" numeric state={breakdownSort()} onToggle={(c) => setBreakdownSort((s) => toggleSort(s, c, "desc"))}>
                Ср. шт.
              </SortTh>
              <SortTh column="unitDiv" numeric state={breakdownSort()} onToggle={(c) => setBreakdownSort((s) => toggleSort(s, c, "desc"))}>
                Цена
              </SortTh>
              <SortTh column="avgCostDiv" numeric state={breakdownSort()} onToggle={(c) => setBreakdownSort((s) => toggleSort(s, c, "desc"))}>
                Затраты
              </SortTh>
            </tr>
          </thead>
          <tbody>
            <For each={sortedBreakdown()}>
              {(row) => (
                <tr>
                  <td>{row.ruName}</td>
                  <td data-number="">{row.avgQty.toFixed(2)}</td>
                  <td data-number="">{fmtSmartPrice(row.unitDiv, props.divToChaos, props.divToExalted)}</td>
                  <td data-number="">{fmtDiv(row.avgCostDiv)}</td>
                </tr>
              )}
            </For>
          </tbody>
          <tfoot>
            <tr>
              <th colspan="3">Валовые затраты (до побочных продаж)</th>
              <td data-number="">{fmtDiv(grossBreakdownTotal())}</td>
            </tr>
            <Show when={activeVariant().meanExitRevenueDiv > 0}>
              <tr>
                <th colspan="3">Возврат от побочных продаж полуфабрикатов</th>
                <td data-number="" class="val-profit">
                  −{fmtDiv(activeVariant().meanExitRevenueDiv)}
                </td>
              </tr>
            </Show>
            <tr>
              <th colspan="3">Чистая себестоимость (EV)</th>
              <td data-number="">{fmtDiv(activeVariant().meanNetCostDiv)}</td>
            </tr>
          </tfoot>
        </table>
      </div>

      {/* Step-by-step Russian orb instructions */}
      <div>
        <h3 class="subhead">Пошаговый план с точностью до сферы</h3>
        <ol class="step-ol">
          <For each={activeVariant().stepsRu}>
            {(step) => (
              <li class="step-li" classList={{ key: Boolean(step.keyStep) }}>
                <div class="step-title">{step.titleRu}</div>
                <div>{step.detailRu}</div>
                <Show when={step.orbsRu.length > 0}>
                  <div class="step-orbs">Валюта: {step.orbsRu.join(" · ")}</div>
                </Show>
              </li>
            )}
          </For>
        </ol>
      </div>

      <div class="exit-box">
        <strong>Правило выхода:</strong> {props.craft.exitRuleRu}
      </div>

      <Show when={props.craft.sellFilterHint}>
        <div class="filter-copy-row">
          <span>{props.craft.sellFilterHint}</span>
          <button type="button" class="btn btn-quiet" onClick={copyFilter}>
            {copied() ? "Скопировано" : "Копировать"}
          </button>
        </div>
      </Show>
    </aside>
  );
};
