import { JSX } from "solid-js";

export type SortDir = "asc" | "desc";

export interface SortState<K extends string> {
  key: K;
  dir: SortDir;
}

export function toggleSort<K extends string>(
  prev: SortState<K>,
  key: K,
  defaultDir: SortDir = "desc"
): SortState<K> {
  if (prev.key === key) {
    return { key, dir: prev.dir === "desc" ? "asc" : "desc" };
  }
  return { key, dir: defaultDir };
}

export function compareText(a: string, b: string): number {
  return a.localeCompare(b, "ru", { sensitivity: "base", numeric: true });
}

interface SortThProps<K extends string> {
  column: K;
  state: SortState<K>;
  onToggle: (column: K) => void;
  numeric?: boolean;
  children: JSX.Element;
}

export function SortTh<K extends string>(props: SortThProps<K>) {
  const isActive = () => props.state.key === props.column;
  const ariaSort = () =>
    isActive() ? (props.state.dir === "asc" ? "ascending" : "descending") : "none";

  return (
    <th
      scope="col"
      data-number={props.numeric ? "" : undefined}
      aria-sort={ariaSort()}
    >
      <button
        type="button"
        class="sort-btn"
        classList={{ active: isActive(), numeric: Boolean(props.numeric) }}
        onClick={() => props.onToggle(props.column)}
      >
        <span>{props.children}</span>
        <span class="sort-ind" aria-hidden="true">
          {isActive() ? (props.state.dir === "asc" ? "↑" : "↓") : "↕"}
        </span>
      </button>
    </th>
  );
}
