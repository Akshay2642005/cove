export function CornerMarks({
  top = false,
  bottom = true,
}: {
  top?: boolean;
  bottom?: boolean;
}) {
  return (
    <div
      aria-hidden="true"
      className="pointer-events-none absolute inset-0 z-10 hidden lg:block"
    >
      {top && (
        <>
          <span className="absolute left-0 top-0 -translate-x-1/2 -translate-y-1/2 select-none font-mono text-sm leading-none text-muted-foreground">
            +
          </span>
          <span className="absolute right-0 top-0 translate-x-1/2 -translate-y-1/2 select-none font-mono text-sm leading-none text-muted-foreground">
            +
          </span>
        </>
      )}
      {bottom && (
        <>
          <span className="absolute bottom-0 left-0 -translate-x-1/2 translate-y-1/2 select-none font-mono text-sm leading-none text-muted-foreground">
            +
          </span>
          <span className="absolute bottom-0 right-0 translate-x-1/2 translate-y-1/2 select-none font-mono text-sm leading-none text-muted-foreground">
            +
          </span>
        </>
      )}
    </div>
  );
}
