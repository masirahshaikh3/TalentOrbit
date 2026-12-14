import { useCallback, useEffect, useState } from "react";

/** Result of a one-shot request started by `useAsync`. */
export interface AsyncResource<T> {
  /** The last successful payload, or null before the first success. */
  data: T | null;
  /** The failure that stopped the last attempt, or null. */
  error: unknown;
  /** True while the first (or a retried) request is in flight. */
  loading: boolean;
  /** Re-run the request; the previous data stays visible meanwhile. */
  reload: () => void;
}

/**
 * Run an async loader whenever `deps` change.
 *
 * The page keeps whatever it already rendered while a refresh is in flight, so
 * retrying never flashes an empty screen. Under `renderToString` the effect
 * never runs, which leaves `loading: true` — exactly the state a server render
 * should show.
 */
export function useAsync<T>(load: () => Promise<T>, deps: readonly unknown[]): AsyncResource<T> {
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState<unknown>(null);
  const [loading, setLoading] = useState(true);
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setError(null);

    void load()
      .then((value) => {
        if (cancelled) return;
        setData(value);
        setError(null);
        setLoading(false);
      })
      .catch((failure: unknown) => {
        if (cancelled) return;
        setError(failure);
        setLoading(false);
      });

    return () => {
      cancelled = true;
    };
    // `load` is intentionally read from the render that scheduled the effect;
    // callers list every value it closes over in `deps`.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [...deps, attempt]);

  const reload = useCallback(() => setAttempt((value) => value + 1), []);

  return { data, error, loading, reload };
}

/** Debounce a rapidly changing value (search boxes) by `delay` milliseconds. */
export function useDebounced<T>(value: T, delay = 300): T {
  const [debounced, setDebounced] = useState(value);

  useEffect(() => {
    const timer = setTimeout(() => setDebounced(value), delay);
    return () => clearTimeout(timer);
  }, [value, delay]);

  return debounced;
}
