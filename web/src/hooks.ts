import { useEffect } from "react";

/** fn をすぐ 1 回呼び、enabled の間は ms ごとに呼び直す。 */
export function usePolling(fn: () => void, ms: number, enabled = true) {
  useEffect(() => {
    fn();
    if (!enabled) return;
    const t = setInterval(fn, ms);
    return () => clearInterval(t);
  }, [fn, ms, enabled]);
}
