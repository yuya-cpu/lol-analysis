import { AnalystApp } from "@/components/AnalystApp";
import { SiteHeader } from "@/components/SiteHeader";
import { loadGameCatalog } from "@/lib/catalog";
import type { Catalog } from "@/lib/types";

export default async function Home() {
  let catalog: Catalog | null = null;
  try {
    catalog = await loadGameCatalog();
  } catch {
    catalog = null;
  }

  return (
    <>
      <SiteHeader />
      <AnalystApp catalog={catalog} />
    </>
  );
}
