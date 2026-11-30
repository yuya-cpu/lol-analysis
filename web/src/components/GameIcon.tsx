import Image from "next/image";

type GameIconProps = {
  src?: string;
  name: string;
  size: number;
};

export function GameIcon({ src, name, size }: GameIconProps) {
  const initial = name.trim().slice(0, 1) || "?";
  return (
    <span
      data-icon="true"
      className="relative inline-grid shrink-0 place-items-center overflow-hidden rounded-md bg-surface-2 text-[11px] font-medium text-muted"
      style={{ width: size, height: size }}
    >
      <span aria-hidden="true" data-fallback="true">
        {initial}
      </span>
      {src ? (
        <Image
          src={src}
          alt=""
          fill
          unoptimized
          sizes={`${size}px`}
          className="object-cover"
          onLoad={(event) => {
            const fallback = event.currentTarget
              .closest("[data-icon]")
              ?.querySelector("[data-fallback]");
            if (fallback instanceof HTMLElement) {
              fallback.style.display = "none";
            }
          }}
          onError={(event) => {
            event.currentTarget.style.display = "none";
          }}
        />
      ) : null}
    </span>
  );
}
