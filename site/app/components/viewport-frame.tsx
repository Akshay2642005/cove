export function ViewportFrame() {
  return (
    <div
      aria-hidden="true"
      className="pointer-events-none fixed inset-0 z-40 hidden lg:block"
    >
      <span className="absolute left-4 top-4 select-none font-mono text-sm leading-none text-foreground/25">
        +
      </span>
      <span className="absolute right-4 top-4 select-none font-mono text-sm leading-none text-foreground/25">
        +
      </span>
      <span className="absolute bottom-4 left-4 select-none font-mono text-sm leading-none text-foreground/25">
        +
      </span>
      <span className="absolute bottom-4 right-4 select-none font-mono text-sm leading-none text-foreground/25">
        +
      </span>
    </div>
  );
}
