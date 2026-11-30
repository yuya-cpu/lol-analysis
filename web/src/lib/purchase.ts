import type { MatchItemEvent } from "@/lib/types";

export function purchaseSequence(events: MatchItemEvent[] | null) {
  const ordered = [...(events ?? [])].sort((a, b) => a.sequence - b.sequence);
  const bought: MatchItemEvent[] = [];
  for (const event of ordered) {
    if (event.eventType === "ITEM_PURCHASED") {
      bought.push(event);
      continue;
    }
    if (event.eventType !== "ITEM_UNDO") {
      continue;
    }
    for (let index = bought.length - 1; index >= 0; index -= 1) {
      if (bought[index]?.itemId === event.itemId) {
        bought.splice(index, 1);
        break;
      }
    }
  }
  return bought;
}
