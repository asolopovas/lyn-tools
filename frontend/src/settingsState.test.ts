import { ref } from "vue";
import { describe, expect, it, vi } from "vitest";
import { useSettingsState } from "./settingsState";
import type { LynConfig, WailsApp } from "./types";

function setup(wslReturn: unknown) {
  const api = { WSLDistros: async () => wslReturn } as unknown as WailsApp;
  return useSettingsState({
    cfg: ref<LynConfig | null>(null),
    status: ref(""),
    updateMatches: async () => {},
    cacheState: () => {},
    closeSettings: () => {},
    api,
  });
}

describe("loadWSLDistros", () => {
  it("coalesces a null backend result to an empty array", async () => {
    const state = setup(null);
    await state.loadWSLDistros();
    expect(state.wslDistros.value).toEqual([]);
  });

  it("keeps a returned distro list", async () => {
    const state = setup(["Ubuntu"]);
    await state.loadWSLDistros();
    expect(state.wslDistros.value).toEqual(["Ubuntu"]);
  });
});

describe("individual folders", () => {
  it("adds, deduplicates, saves, and removes a folder separately from scan roots", async () => {
    vi.stubGlobal("window", { setTimeout: () => 0 });
    try {
      const cfg = ref<LynConfig | null>({ scanner: { roots: ["~/src"] } } as LynConfig);
      const save = vi.fn(async (next: LynConfig) => next);
      const state = useSettingsState({
        cfg,
        status: ref(""),
        updateMatches: async () => {},
        cacheState: () => {},
        closeSettings: () => {},
        api: {
          ChooseFolder: async () => " /home/example/config ",
          SaveConfig: save,
        } as unknown as WailsApp,
      });
      await state.browseFolder();
      await state.browseFolder();
      expect(cfg.value?.scanner.folders).toEqual(["/home/example/config"]);
      expect(cfg.value?.scanner.roots).toEqual(["~/src"]);
      await state.saveSettings();
      expect(save).toHaveBeenCalledWith(cfg.value);
      state.removeFolder(0);
      expect(cfg.value?.scanner.folders).toEqual([]);
    } finally {
      vi.unstubAllGlobals();
    }
  });
});
