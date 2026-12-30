import { Component, For, Show, createEffect, createMemo, createSignal } from "solid-js";
import { CraftFlowDiagram } from "~/components/CraftFlowDiagram";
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
  onClose: () => void;
}

const PRIORITY_LABEL: Record<string, string> = {
  must: "Обязательно",
  high: "Ценно",
  bonus: "Бонус"
};

export const CraftInspector: Component<CraftInspectorProps> = (props) => {
  const [whiteInput, setWhiteInput] = createSignal(String(props.craft.floor.whiteBaseDiv));
  const [prepInput, setPrepInput] = createSignal(String(props.craft.floor.prepBaseDiv));
  const [sellFloorInput, setSellFloorInput] = createSignal(String(props.craft.floor.sellFloorDiv));
  const [sellHighInput, setSellHighInput] = createSignal(String(props.craft.floor.sellHighDiv));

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
    <div class="craft-modal" role="document">
      {/* Sticky Modal Header */}
      <header class="modal-head">
        <div class="modal-head-info">
          <div class="modal-title-line">
            <h2 class="modal-title">
              #{props.craft.rank}. {props.craft.nameRu}
            </h2>
            <span class="m-slot-tag">{props.craft.slotRu}</span>
            <span class={props.craft.floor.isLive ? "badge badge-live" : "badge badge-est"}>
              {props.craft.floor.isLive ? "МВ онлайн" : "оценка"}
            </span>
            <Show when={props.craft.isTrap}>
              <span class="badge badge-trap">Ловушка</span>
            </Show>
          </div>
          <div class="modal-sub">
            <strong>Базы:</strong> {props.craft.basesRu}
          </div>
          <div class="modal-sub">
            <strong>Цель:</strong> {props.craft.targetSpecRu}
          </div>
        </div>

        <div class="modal-head-actions">
          <Show when={props.craft.sellTradeUrl}>
            {(url) => (
              <a
                class="btn btn-primary btn-quiet trade-btn"
                href={url()}
                target="_blank"
                rel="noopener noreferrer"
                title={props.craft.sellFilterHint}
              >
                Готовый на Trade2 ↗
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
          <button
            type="button"
            class="btn btn-quiet modal-close-btn"
            aria-label="Закрыть окно рецепта"
            onClick={() => props.onClose()}
          >
            ✕ Закрыть
          </button>
        </div>
      </header>

      <div class="modal-body">
        <Show when={props.tradeError}>
          <div class="status-err" role="alert">
            {props.tradeError}
          </div>
        </Show>

        {/* 5-metric KPI strip */}
        <section class="modal-kpi-strip" aria-label="Ключевые показатели симуляции">
          <div class="metric-cell">
            <span class="metric-label">Чистая маржа (МВ)</span>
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
            <span class="metric-label">Окупаемость (ROI)</span>
            <span
              class="metric-value"
              classList={{
                "val-profit": activeVariant().roiFloorPct > 0,
                "val-loss": activeVariant().roiFloorPct <= 0
              }}
            >
              {fmtPct(activeVariant().roiFloorPct)}
            </span>
          </div>
          <div class="metric-cell">
            <span class="metric-label">Затраты EV (ср.)</span>
            <span class="metric-value">{fmtDiv(activeVariant().meanNetCostDiv)}</span>
          </div>
          <div class="metric-cell">
            <span class="metric-label">Медиана P50 / Банк P90</span>
            <span class="metric-value">
              {activeVariant().medianCostDiv.toFixed(1)} / {activeVariant().recommendedBankDiv.toFixed(0)} Бож.
            </span>
          </div>
          <div class="metric-cell">
            <span class="metric-label">Мин. цена ({props.craft.floor.listingsIB} лот.)</span>
            <span class="metric-value">
              {fmtSmartPrice(props.craft.floor.sellFloorDiv, props.divToChaos, props.divToExalted)}
            </span>
          </div>
        </section>

        {/* Strategy picker when competing strategies exist */}
        <Show when={props.craft.variants.length > 1}>
          <section>
            <h3 class="subhead">Выбор стратегии крафта ({activeVariant().trials.toLocaleString("ru-RU")} симуляций)</h3>
            <div class="variant-grid">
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
                      <span>База: {v.baseModeRu}</span>
                      <span>EV: {fmtDiv(v.meanNetCostDiv)}</span>
                      <span>P90: {v.p90CostDiv.toFixed(0)} Бож.</span>
                      <span>ROI: {fmtPct(v.roiFloorPct)}</span>
                    </div>
                  </button>
                )}
              </For>
            </div>
          </section>
        </Show>

        {/* Curated valuable mods checklist */}
        <Show when={(props.craft.valuableMods?.length ?? 0) > 0}>
          <section class="mods-section">
            <div class="section-head-row">
              <h3 class="subhead">Самые ценные свойства для этого рецепта</h3>
              <span class="status-note">Что нужно поймать и сохранить на предмете по ходу крафта</span>
            </div>
            <div class="mods-grid">
              <For each={props.craft.valuableMods}>
                {(mod) => (
                  <div class="mod-card" classList={{ [`mod-prio-${mod.priority}`]: true }}>
                    <div class="mod-card-top">
                      <span class="mod-slot-pill">{mod.slotRu}</span>
                      <span class={`mod-prio-pill mod-prio-pill-${mod.priority}`}>
                        {PRIORITY_LABEL[mod.priority] ?? mod.priority}
                      </span>
                    </div>
                    <div class="mod-name">{mod.nameRu}</div>
                    <div class="mod-target">Ориентир: <strong>{mod.targetRu}</strong></div>
                    <div class="mod-why">{mod.whyRu}</div>
                  </div>
                )}
              </For>
            </div>
          </section>
        </Show>

        {/* Full horizontal branching flowchart with per-stage expected mods & Trade2 links */}
        <section>
          <div class="section-head-row">
            <h3 class="subhead">Блок-схема крафта (1 валюта = 1 узел + переход на Trade2 на каждом этапе)</h3>
            <span class="status-note">
              Сравнивайте «~EV до этапа» с ценой на Trade2 — если готовый полуфабрикат дешевле, пропускайте ранние шаги
            </span>
          </div>
          <CraftFlowDiagram
            steps={activeVariant().flow ?? []}
            divToChaos={props.divToChaos}
            divToExalted={props.divToExalted}
          />
        </section>

        <div class="exit-box">
          <strong>Правило выхода:</strong> {props.craft.exitRuleRu}
        </div>

        {/* Collapsible secondary details side by side on wide modals */}
        <div class="modal-details-grid">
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
        </div>
      </div>
    </div>
  );
};
