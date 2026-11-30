export function SiteHeader() {
  return (
    <header className="border-b border-line bg-surface">
      <div className="mx-auto flex w-full max-w-6xl flex-col gap-1 px-4 py-4">
        <p className="text-xs font-medium tracking-[0.14em] text-accent">LOL ANALYST</p>
        <h1 className="text-xl font-semibold">対面分析</h1>
        <p className="text-sm text-muted">
          自分の戦績から、相手チャンピオンへのおすすめを出します。
        </p>
      </div>
    </header>
  );
}
