import { Component, For, Show, createSignal } from "solid-js";
import { FlowStep, fmtDiv, fmtSmartPrice } from "~/lib/api";

interface CraftFlowDiagramProps {
  steps: FlowStep[];
  divToChaos: number;
  divToExalted: number;
}

type FlowLayout = "horizontal" | "compact" | "vertical";

const KIND_TAG: Record<FlowStep["kind"], string> = {
  base: "База",
  omen: "Предзнаменование",
  orb: "Валюта",
  decision: "Шанс RNG",
  finish: "Финиш"
};

export const CraftFlowDiagram: Component<CraftFlowDiagramProps> = (props) => {
  const [layout, setLayout] = createSignal<FlowLayout>("horizontal");
  const [dragging, setDragging] = createSignal(false);

  let scrollerRef: HTMLDivElement | undefined;
  let dragStartX = 0;
  let dragStartScroll = 0;

  function onMouseDown(e: MouseEvent) {
    if (layout() === "vertical" || !scrollerRef) return;
    // Do not hijack clicks on links or buttons inside nodes.
    const target = e.target as HTMLElement | null;
    if (target?.closest("a, button, input, select")) return;
    setDragging(true);
    dragStartX = e.pageX;
    dragStartScroll = scrollerRef.scrollLeft;
  }

  function onMouseMove(e: MouseEvent) {
    if (!dragging() || !scrollerRef) return;
    e.preventDefault();
    const dx = e.pageX - dragStartX;
    scrollerRef.scrollLeft = dragStartScroll - dx;
  }

  function stopDrag() {
    if (dragging()) setDragging(false);
  }

  function scrollByStep(dir: number) {
    if (!scrollerRef) return;
    scrollerRef.scrollBy({ left: dir * 320, behavior: "smooth" });
  }

  return (
    <div class="fc-shell">
      <div class="fc-toolbar">
        <div class="fc-legend" aria-label="Условные обозначения блок-схемы">
          <span class="fc-leg-item">
            <span class="fc-dot fc-dot-base" /> База
          </span>
          <span class="fc-leg-item">
            <span class="fc-dot fc-dot-omen" /> Предзнаменование
          </span>
          <span class="fc-leg-item">
            <span class="fc-dot fc-dot-orb" /> Валюта
          </span>
          <span class="fc-leg-item">
            <span class="fc-dot fc-dot-decision" /> RNG-ветвление
          </span>
          <span class="fc-leg-item">
            <span class="fc-dot fc-dot-finish" /> Финиш
          </span>
        </div>

        <div class="fc-controls">
          <Show when={layout() !== "vertical"}>
            <div class="fc-pan-btns">
              <button
                type="button"
                class="btn btn-quiet"
                aria-label="Прокрутить схему влево"
                onClick={() => scrollByStep(-1)}
              >
                ←
              </button>
              <button
                type="button"
                class="btn btn-quiet"
                aria-label="Прокрутить схему вправо"
                onClick={() => scrollByStep(1)}
              >
                →
              </button>
            </div>
          </Show>
          <div class="fc-mode-switch" role="group" aria-label="Вид блок-схемы">
            <button
              type="button"
              class="fc-mode-btn"
              classList={{ active: layout() === "horizontal" }}
              onClick={() => setLayout("horizontal")}
            >
              Схема ↔
            </button>
            <button
              type="button"
              class="fc-mode-btn"
              classList={{ active: layout() === "compact" }}
              onClick={() => setLayout("compact")}
            >
              Компакт
            </button>
            <button
              type="button"
              class="fc-mode-btn"
              classList={{ active: layout() === "vertical" }}
              onClick={() => setLayout("vertical")}
            >
              Список ↕
            </button>
          </div>
        </div>
      </div>

      <div
        ref={scrollerRef}
        class="fc-canvas"
        classList={{
          "fc-compact": layout() === "compact",
          "fc-vertical": layout() === "vertical",
          "fc-dragging": dragging()
        }}
        onMouseDown={onMouseDown}
        onMouseMove={onMouseMove}
        onMouseUp={stopDrag}
        onMouseLeave={stopDrag}
      >
        <div class="fc-track" role="list" aria-label="Блок-схема крафта по этапам">
          <For each={props.steps}>
            {(step, idx) => {
              const isLast = () => idx() === props.steps.length - 1;
              const hasBranch = () => Boolean(step.onFailRu);

              return (
                <div class="fc-unit" role="listitem">
                  <div class="fc-col">
                    <article
                      class="fc-node"
                      classList={{
                        [`fc-kind-${step.kind}`]: true,
                        "fc-key": Boolean(step.isKey)
                      }}
                    >
                      <div class="fc-node-head">
                        <span class="fc-step-num">{String(step.stepNum).padStart(2, "0")}</span>
                        <span class="fc-kind-tag">{KIND_TAG[step.kind]}</span>
                        <Show when={step.chancePct && step.chancePct > 0}>
                          <span class="fc-chance">{step.chancePct!.toFixed(0)}%</span>
                        </Show>
                      </div>

                      <div class="fc-action-sub">{step.actionRu}</div>

                      <div class="fc-node-main">
                        <Show when={step.imageUrl}>
                          {(src) => (
                            <img
                              class="fc-icon"
                              src={src()}
                              alt=""
                              width="32"
                              height="32"
                              loading="lazy"
                              onError={(e) => {
                                e.currentTarget.style.display = "none";
                              }}
                            />
                          )}
                        </Show>
                        <div class="fc-cur-col">
                          <div class="fc-cur-name">{step.currencyRu}</div>
                          <div class="fc-cur-meta">
                            <Show when={step.qtyLabel}>
                              <span class="fc-qty">{step.qtyLabel}</span>
                            </Show>
                            <Show when={step.kind !== "finish" && (step.unitPriceDiv ?? 0) > 0}>
                              <span class="fc-unit-price">
                                {fmtSmartPrice(step.unitPriceDiv!, props.divToChaos, props.divToExalted)}
                              </span>
                            </Show>
                          </div>
                        </div>
                      </div>

                      <Show when={step.expectedModsRu}>
                        <div class="fc-expect">
                          <span class="fc-expect-label">После этапа на предмете</span>
                          <span class="fc-expect-text">{step.expectedModsRu}</span>
                        </div>
                      </Show>

                      <Show when={step.tradeUrl || (step.stageCostDiv ?? 0) > 0}>
                        <div class="fc-node-foot">
                          <Show
                            when={step.kind !== "finish"}
                            fallback={<span class="fc-stage-cost">Мин. продажа МВ</span>}
                          >
                            <span
                              class="fc-stage-cost"
                              title="Примерные накопленные затраты EV от старта до этого этапа"
                            >
                              ~{fmtDiv(step.stageCostDiv ?? 0)} до этапа
                            </span>
                          </Show>
                          <Show when={step.tradeUrl}>
                            {(url) => (
                              <a
                                class="fc-trade-btn"
                                href={url()}
                                target="_blank"
                                rel="noopener noreferrer"
                                title={step.tradeHintRu || "Проверить на Trade2 (Мгновенный выкуп) — возможно, выгоднее купить сразу с этого этапа"}
                              >
                                {step.tradeLabelRu || "Trade2 ↗"}
                              </a>
                            )}
                          </Show>
                        </div>
                      </Show>
                    </article>

                    {/* Decision fork branch dropping below the main horizontal node */}
                    <Show when={hasBranch()}>
                      <div class="fc-fork">
                        <div class="fc-fork-stem">
                          <svg
                            class="fc-fork-svg"
                            viewBox="0 0 24 28"
                            width="24"
                            height="28"
                            aria-hidden="true"
                          >
                            <line
                              x1="12"
                              y1="0"
                              x2="12"
                              y2="22"
                              stroke="currentColor"
                              stroke-width="1.8"
                              stroke-dasharray={step.failKind === "loop" ? "3 3" : undefined}
                            />
                            <polyline
                              points="7,17 12,23 17,17"
                              fill="none"
                              stroke="currentColor"
                              stroke-width="1.8"
                              stroke-linecap="round"
                              stroke-linejoin="round"
                            />
                          </svg>
                          <span class={`fc-fork-pill fc-fork-pill-${step.failKind || "restart"}`}>
                            {step.failKind === "loop"
                              ? "↺ Повтор"
                              : step.failKind === "reset"
                                ? "↺ Откат"
                                : step.failKind === "exit"
                                  ? "↗ Сбыт"
                                  : "✕ Промах"}
                          </span>
                        </div>

                        <div class={`fc-branch fc-branch-${step.failKind || "restart"}`}>
                          <div class="fc-branch-text">{step.onFailRu}</div>
                          <Show when={step.resetSteps && step.resetSteps.length > 0}>
                            <div class="fc-reset-chain">
                              <For each={step.resetSteps}>
                                {(sub, sIdx) => (
                                  <>
                                    <div class="fc-reset-chip">
                                      <Show when={sub.imageUrl}>
                                        {(src) => (
                                          <img
                                            class="flow-icon-sm"
                                            src={src()}
                                            alt=""
                                            width="18"
                                            height="18"
                                            loading="lazy"
                                            onError={(e) => {
                                              e.currentTarget.style.display = "none";
                                            }}
                                          />
                                        )}
                                      </Show>
                                      <span class="flow-reset-name">{sub.currencyRu}</span>
                                      <span class="flow-reset-price">
                                        {fmtSmartPrice(sub.unitPriceDiv, props.divToChaos, props.divToExalted)}
                                      </span>
                                    </div>
                                    <Show when={sIdx() < (step.resetSteps?.length ?? 0) - 1}>
                                      <span class="flow-reset-sep" aria-hidden="true">→</span>
                                    </Show>
                                  </>
                                )}
                              </For>
                            </div>
                          </Show>
                        </div>
                      </div>
                    </Show>
                  </div>

                  {/* Horizontal arrow connector to the next node */}
                  <Show when={!isLast()}>
                    <div
                      class="fc-edge"
                      classList={{ "fc-edge-success": Boolean(step.onSuccessRu) }}
                    >
                      <Show when={step.onSuccessRu}>
                        <span class="fc-edge-label" title={step.onSuccessRu}>
                          ✓ {step.onSuccessRu}
                        </span>
                      </Show>
                      <svg
                        class="fc-edge-svg-h"
                        viewBox="0 0 46 20"
                        width="46"
                        height="20"
                        aria-hidden="true"
                      >
                        <line x1="0" y1="10" x2="38" y2="10" stroke="currentColor" stroke-width="2" />
                        <polyline
                          points="32,4 40,10 32,16"
                          fill="none"
                          stroke="currentColor"
                          stroke-width="2"
                          stroke-linecap="round"
                          stroke-linejoin="round"
                        />
                      </svg>
                      <svg
                        class="fc-edge-svg-v"
                        viewBox="0 0 20 26"
                        width="20"
                        height="26"
                        aria-hidden="true"
                      >
                        <line x1="10" y1="0" x2="10" y2="20" stroke="currentColor" stroke-width="2" />
                        <polyline
                          points="5,15 10,21 15,15"
                          fill="none"
                          stroke="currentColor"
                          stroke-width="2"
                          stroke-linecap="round"
                          stroke-linejoin="round"
                        />
                      </svg>
                    </div>
                  </Show>
                </div>
              );
            }}
          </For>
        </div>
      </div>
    </div>
  );
};
