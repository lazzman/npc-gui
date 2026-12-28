import { afterEach, describe, expect, it, vi } from "vitest";
import { createPinia, setActivePinia } from "pinia";
import { backend } from "@/lib/backend";
import { emptyProfile, type ProfilesSaveResult } from "@/lib/types";
import { useProfilesStore } from "./profiles";

afterEach(() => {
  vi.restoreAllMocks();
});

describe("profile import selection", () => {
  it("keeps the current selection until the view accepts the import", async () => {
    setActivePinia(createPinia());
    const store = useProfilesStore();
    const current = { ...emptyProfile(), id: "current" };
    const imported = { ...emptyProfile(), id: "imported" };
    store.setAll([current]);
    store.select(current.id);
    vi.spyOn(backend, "commitImport").mockResolvedValue({
      profiles: [imported],
      result: { ok: true },
    } as ProfilesSaveResult);

    await store.commitImport([imported]);

    expect(store.selectedId).toBe(current.id);
    expect(store.items.map((profile) => profile.id)).toEqual([
      current.id,
      imported.id,
    ]);
  });

  it("rejects a second import while the first commit is pending", async () => {
    setActivePinia(createPinia());
    const store = useProfilesStore();
    const imported = { ...emptyProfile(), id: "imported" };
    let resolvePending!: (result: ProfilesSaveResult) => void;
    const pending = new Promise<ProfilesSaveResult>((resolve) => {
      resolvePending = resolve;
    });
    const commit = vi.spyOn(backend, "commitImport").mockReturnValue(pending);

    const first = store.commitImport([imported]);
    expect(store.importCommitInFlight).toBe(true);
    const second = await store.commitImport([imported]);
    expect(second.result.ok).toBe(false);
    expect(commit).toHaveBeenCalledTimes(1);

    resolvePending({ profiles: [imported], result: { ok: true } });
    await first;
    expect(store.importCommitInFlight).toBe(false);
  });
});
