import { Component, For, Show } from "solid-js";
import { FlowStep, fmtSmartPrice } from "~/lib/api";

interface CraftFlowDiagramProps {
  steps: FlowStep[];
  divToChaos: number;
  divToExalted: number;
}

const KIND_TAG: Record<FlowStep["kind"], string> = {
  base: "База",
  omen: "Предзнаменование",
  orb: "1 валюта",
  decision: "Шанс RNG",
  finish: "Финиш"
};

export const CraftFlowDiagram: Component<CraftFlowDiagramProps> = (props) => {
  return (
    <div class="flow-diagram" role="list" aria-label="Схема крафта по шагам">
      <For each={props.steps}>
        {(step, idx) => {
          const isLast = () => idx() === props.steps.length - 1;
          const hasBranch = () => Boolean(step.onFailRu);

          return (
            <div class="flow-item" role="listitem">
              <div
                class="flow-node"
                classList={{
                  [`flow-kind-${step.kind}`]: true,
                  "flow-key": Boolean(step.isKey)
                }}
              >
                <div class="flow-node-top">
                  <span class="flow-num">{String(step.stepNum).padStart(2, "0")}</span>
                  <span class="flow-tag">{KIND_TAG[step.kind]}</span>
                  <span class="flow-action">{step.actionRu}</span>
                  <Show when={step.chancePct && step.chancePct > 0}>
                    <span class="flow-chance">{step.chancePct!.toFixed(0)}%</span>
                  </Show>
                </div>

                <div class="flow-node-main">
                  <Show when={step.imageUrl}>
                    {(src) => (
                      <img
                        class="flow-icon"
                        src={src()}
                        alt=""
                        width="28"
                        height="28"
                        loading="lazy"
                        onError={(e) => {
                          e.currentTarget.style.display = "none";
                        }}
                      />
                    )}
                  </Show>
                  <div class="flow-currency-col">
                    <div class="flow-currency-row">
                      <span class="flow-currency-name">{step.currencyRu}</span>
                      <Show when={step.qtyLabel}>
                        <span class="flow-qty">{step.qtyLabel}</span>
                      </Show>
                      <Show when={step.kind !== "finish" && (step.unitPriceDiv ?? 0) > 0}>
                        <span class="flow-price">
                          {fmtSmartPrice(step.unitPriceDiv!, props.divToChaos, props.divToExalted)}
                        </span>
                      </Show>
                    </div>
                    <Show when={step.detailRu}>
                      <div class="flow-detail">{step.detailRu}</div>
                    </Show>
                  </div>
                </div>
              </div>

              {/* Forked branch + vertical arrow connector to next step */}
              <Show when={!isLast()}>
                <div class="flow-edge" classList={{ "flow-edge-branch": hasBranch() }}>
                  <div class="flow-spine">
                    <svg class="flow-arrow-svg" viewBox="0 0 20 26" width="20" height="26" aria-hidden="true">
                      <line x1="10" y1="0" x2="10" y2="20" stroke="currentColor" stroke-width="1.8" />
                      <polyline points="5,15 10,21 15,15" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" />
                    </svg>
                    <Show when={step.onSuccessRu}>
                      <span class="flow-pass-label">✓ {step.onSuccessRu}</span>
                    </Show>
                  </div>

                  <Show when={step.onFailRu}>
                    <div class={`flow-branch flow-branch-${step.failKind || "restart"}`}>
                      <div class="flow-branch-head">
                        <span class="flow-branch-glyph" aria-hidden="true">
                          {step.failKind === "loop" ? "↺" : step.failKind === "reset" ? "↺" : step.failKind === "exit" ? "↗" : "✕"}
                        </span>
                        <span>{step.onFailRu}</span>
                      </div>

                      <Show when={step.resetSteps && step.resetSteps.length > 0}>
                        <div class="flow-reset-chain">
                          <For each={step.resetSteps}>
                            {(sub, sIdx) => (
                              <>
                                <div class="flow-reset-node">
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
                  </Show>
                </div>
              </Show>
            </div>
          );
        }}
      </For>
    </div>
  );
};
