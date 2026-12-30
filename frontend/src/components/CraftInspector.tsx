import { Component, For, Show, createEffect, createMemo, createSignal } from "solid-js";
import { SortTh, compareText, toggleSort } from "~/components/SortTh";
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
import { setUiState, uiState } from "~/lib/store";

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

export const CraftInspector: Component<CraftInspectorProps> = (props) => {
  const [whiteInput, setWhiteInput] = createSignal(String(props.craft.floor.whiteBaseDiv));
  const [prepInput, setPrepInput] = createSignal(String(props.craft.floor.prepBaseDiv));
  const [sellFloorInput, setSellFloorInput] = createSignal(String(props.craft.floor.sellFloorDiv));
  const [sellHighInput, setSellHighInput] = createSignal(String(props.craft.floor.sellHighDiv));

  // Sync draft editor fields whenever the selected craft or its floor updates.
  createEffect(() => {
    const c = props.craft;
    setWhiteInput(String(c.floor.whiteBaseDiv));
    setPrepInput(String(c.floor.prepBaseDiv));
    setSellFloorInput(String(c.floor.sellFloorDiv));
    setSellHighInput(String(c.floor.sellHighDiv));
  });

  const activeVariant = createMemo<VariantSimResult>(() => {
    const savedId = uiState.selectedVariants[props.craft.id];
    if (savedId) {
      const found = props.craft.variants.find((v) => v.variantId === savedId);
      if (found) return found;
    }
    return props.craft.best;
  });

  const grossBreakdownTotal = createMemo(() =>
    activeVariant().breakdown.reduce((acc, row) => acc + row.avgCostDiv, 0)
  );

  const sortedBreakdown = createMemo(() => {
    const { key, dir } = uiState.breakdownSort;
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

  return (
    <aside class="panel inspector" aria-label="Инспектор выбранного крафта">
      <div class="insp-head">
        <div class="insp-title">
          #{props.craft.rank}. {props.craft.nameRu}
        </div>
        <div class="insp-sub">
          Базы: {props.craft.basesRu}
        </div>
        <div class="insp-sub">
          Цель: {props.craft.targetSpecRu}
        </div>

        <div class="insp-actions">
          <Show when={props.craft.sellTradeUrl}>
            {(url) => (
              <a
                class="btn btn-primary btn-quiet trade-btn"
                href={url()}
                target="_blank"
                rel="noopener noreferrer"
                title={props.craft.sellFilterHint}
              >
                Сверить на Trade2 ↗
              </a>
            )}
          </Show>
          <Show when={props.craft.baseTradeUrl}>
            {(url) => (
              <a
                class="btn btn-quiet trade-btn"
                href={url()}
                target="_blank"
                rel="noopener noreferrer"
                title={props.craft.baseFilterHint}
              >
                База на Trade2 ↗
              </a>
            )}
          </Show>
          <button
            type="button"
            class="btn btn-quiet"
            disabled={props.tradeBusy}
            onClick={() => props.onRefreshTrade(props.craft.id)}
          >
            {props.tradeBusy ? "Запрос…" : "Обновить МВ"}
          </button>
        </div>
      </div>

      <Show when={props.tradeError}>
        <div class="status-err" role="alert">
          {props.tradeError}
        </div>
      </Show>

      {/* Compact 3-metric summary */}
      <div class="metric-grid">
        <div class="metric-cell">
          <span class="metric-label">Маржа / ROI</span>
          <span
            class="metric-value"
            classList={{
              "val-profit": activeVariant().netMarginFloorDiv > 0,
              "val-loss": activeVariant().netMarginFloorDiv <= 0
            }}
          >
            {fmtSignedDiv(activeVariant().netMarginFloorDiv)} ({fmtPct(activeVariant().roiFloorPct)})
          </span>
        </div>
        <div class="metric-cell">
          <span class="metric-label">Затраты EV / P90</span>
          <span class="metric-value">
            {fmtDiv(activeVariant().meanNetCostDiv)} / {activeVariant().p90CostDiv.toFixed(0)} Бож.
          </span>
        </div>
        <div class="metric-cell">
          <span class="metric-label">Мин. цена ({props.craft.floor.listingsIB} лот.)</span>
          <span class="metric-value">
            {fmtSmartPrice(props.craft.floor.sellFloorDiv, props.divToChaos, props.divToExalted)}
          </span>
        </div>
      </div>

      {/* Show strategy picker only when competing strategies exist */}
      <Show when={props.craft.variants.length > 1}>
        <div>
          <h3 class="subhead">Выбор стратегии</h3>
          <div class="variant-list">
            <For each={props.craft.variants}>
              {(v) => (
                <button
                  type="button"
                  class="variant-btn"
                  classList={{ active: activeVariant().variantId === v.variantId }}
                  onClick={() => setUiState("selectedVariants", props.craft.id, v.variantId)}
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
                    <span>EV: {fmtDiv(v.meanNetCostDiv)}</span>
                    <span>P90: {v.p90CostDiv.toFixed(0)} Бож.</span>
                    <span>ROI: {fmtPct(v.roiFloorPct)}</span>
                  </div>
                </button>
              )}
            </For>
          </div>
        </div>
      </Show>

      {/* Primary focus: Step-by-step craft plan */}
      <div>
        <h3 class="subhead">Шаги по крафту</h3>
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

      {/* Collapsible secondary details */}
      <details class="insp-details">
        <summary>Расход валют по симуляции (EV: {fmtDiv(activeVariant().meanNetCostDiv)})</summary>
        <div class="insp-details-body">
          <table class="mini-table">
            <thead>
              <tr>
                <SortTh column="ruName" state={uiState.breakdownSort} onToggle={(c) => setUiState("breakdownSort", toggleSort(uiState.breakdownSort, c, "asc"))}>
                  Валюта / База
                </SortTh>
                <SortTh column="avgQty" numeric state={uiState.breakdownSort} onToggle={(c) => setUiState("breakdownSort", toggleSort(uiState.breakdownSort, c, "desc"))}>
                  Ср. шт.
                </SortTh>
                <SortTh column="unitDiv" numeric state={uiState.breakdownSort} onToggle={(c) => setUiState("breakdownSort", toggleSort(uiState.breakdownSort, c, "desc"))}>
                  Цена
                </SortTh>
                <SortTh column="avgCostDiv" numeric state={uiState.breakdownSort} onToggle={(c) => setUiState("breakdownSort", toggleSort(uiState.breakdownSort, c, "desc"))}>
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
                <th colspan="3">Валовые затраты</th>
                <td data-number="">{fmtDiv(grossBreakdownTotal())}</td>
              </tr>
              <Show when={activeVariant().meanExitRevenueDiv > 0}>
                <tr>
                  <th colspan="3">Побочные продажи</th>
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
      </details>

      <details class="insp-details">
        <summary>Ручная правка цен и пересчёт ({props.craft.floor.source})</summary>
        <div class="insp-details-body">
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
                Обновлено: {fmtTime(props.craft.floor.updatedAt)}
              </span>
              <button type="submit" class="btn btn-primary btn-quiet" disabled={props.simBusy}>
                {props.simBusy ? "Считаю…" : "Пересчитать"}
              </button>
            </div>
          </form>
        </div>
      </details>
    </aside>
  );
};
