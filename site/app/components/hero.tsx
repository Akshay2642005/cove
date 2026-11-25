import Link from "next/link";
import { ArrowRight } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { buttonVariants } from "@/components/ui/button";
import { CornerMarks } from "@/app/components/corner-marks";

/* --- hero artwork: isometric outbox -> queue -> endpoint --------------- */

const TEAL = "var(--primary)";
const GRID = "var(--hr-grid)";

const O = { x: 270, y: 320 }; // cube base centre
const w = 112;
const th = 64;
const sh = 132;

const B_left = { x: O.x - w, y: O.y };
const B_bottom = { x: O.x, y: O.y + th };
const B_right = { x: O.x + w, y: O.y };
const T_top = { x: O.x, y: O.y - th * 2 - sh };
const T_right = { x: O.x + w, y: O.y - sh };
const T_bottom = { x: O.x, y: O.y - sh };
const T_left = { x: O.x - w, y: O.y - sh };

const C = { x: O.x, y: (T_top.y + B_bottom.y) / 2 };

function shrink(p: { x: number; y: number }, k: number) {
  return { x: C.x + (p.x - C.x) * k, y: C.y + (p.y - C.y) * k };
}

const INNER = 0.56;

const plane = {
  outer: [
    { x: O.x, y: O.y - 150 },
    { x: O.x + 265, y: O.y },
    { x: O.x, y: O.y + 150 },
    { x: O.x - 265, y: O.y },
  ],
  inner: [
    { x: O.x, y: O.y - 113 },
    { x: O.x + 200, y: O.y },
    { x: O.x, y: O.y + 113 },
    { x: O.x - 200, y: O.y },
  ],
};

const queue = { x: 500, y: 118 };
const endpoint = { x: O.x + 200, y: O.y };

function Line({
  from,
  to,
  stroke = TEAL,
  width = 1.5,
  dashed = false,
  className,
  strokeOpacity,
}: {
  from: { x: number; y: number };
  to: { x: number; y: number };
  stroke?: string;
  width?: number;
  dashed?: boolean;
  className?: string;
  strokeOpacity?: string;
}) {
  return (
    <line
      x1={from.x}
      y1={from.y}
      x2={to.x}
      y2={to.y}
      stroke={stroke}
      strokeWidth={width}
      strokeOpacity={strokeOpacity}
      strokeLinecap="round"
      strokeDasharray={dashed ? "6 8" : undefined}
      className={className}
    />
  );
}

function Node({
  cx,
  cy,
  r = 7,
  delay = "0s",
}: {
  cx: number;
  cy: number;
  r?: number;
  delay?: string;
}) {
  return (
    <g>
      <circle
        cx={cx}
        cy={cy}
        r={r}
        fill="var(--background)"
        stroke={TEAL}
        strokeWidth="1.5"
        className="node-pulse"
        style={{ animationDelay: delay }}
      />
      <circle cx={cx} cy={cy} r={Math.max(r - 4, 2)} fill={TEAL} />
    </g>
  );
}

function HeroArt() {
  const packetPath = `M ${T_top.x} ${T_top.y} Q ${T_top.x + 60} ${T_top.y - 40} ${queue.x} ${queue.y} Q ${queue.x + 40} ${(queue.y + endpoint.y) / 2} ${endpoint.x} ${endpoint.y}`;

  return (
    <svg
      viewBox="0 0 560 520"
      fill="none"
      role="img"
      aria-label="Events leave the transactional outbox, pass through the queue, and land on your endpoint"
      className="w-full max-w-[540px] overflow-visible"
    >
      <defs>
        <marker
          id="hr-arrow"
          viewBox="0 0 8 8"
          refX="7"
          refY="4"
          markerWidth="7"
          markerHeight="7"
          orient="auto"
        >
          <path d="M0 0 L8 4 L0 8 z" fill={TEAL} />
        </marker>
        <radialGradient id="hr-packet-glow" cx="50%" cy="50%" r="50%">
          <stop offset="0%" stopColor={TEAL} stopOpacity="0.6" />
          <stop offset="100%" stopColor={TEAL} stopOpacity="0" />
        </radialGradient>
      </defs>

      {/* plane — concentric diamonds */}
      <g stroke={GRID} strokeWidth="1">
        <path
          d={`M ${plane.outer[0].x} ${plane.outer[0].y} L ${plane.outer[1].x} ${plane.outer[1].y} L ${plane.outer[2].x} ${plane.outer[2].y} L ${plane.outer[3].x} ${plane.outer[3].y} Z`}
        />
        {plane.inner.map((corner, i) => (
          <Line
            key={i}
            from={plane.outer[i]}
            to={corner}
            stroke={GRID}
            width={1}
          />
        ))}
      </g>
      <path
        d={`M ${plane.inner[0].x} ${plane.inner[0].y} L ${plane.inner[1].x} ${plane.inner[1].y} L ${plane.inner[2].x} ${plane.inner[2].y} L ${plane.inner[3].x} ${plane.inner[3].y} Z`}
        stroke={TEAL}
        strokeOpacity="0.45"
        strokeWidth="1.2"
      />

      {/* cube — the transactional outbox (your database) */}
      <g className="cube-float">
        <path
          d={`M ${T_top.x} ${T_top.y} L ${T_right.x} ${T_right.y} L ${T_bottom.x} ${T_bottom.y} L ${T_left.x} ${T_left.y} Z`}
          fill={TEAL}
          fillOpacity="0.16"
          stroke={TEAL}
          strokeWidth="1.6"
          strokeLinejoin="round"
        />
        <path
          d={`M ${T_left.x} ${T_left.y} L ${T_bottom.x} ${T_bottom.y} L ${B_bottom.x} ${B_bottom.y} L ${B_left.x} ${B_left.y} Z`}
          fill={TEAL}
          fillOpacity="0.08"
          stroke={TEAL}
          strokeWidth="1.6"
          strokeLinejoin="round"
        />
        <path
          d={`M ${T_bottom.x} ${T_bottom.y} L ${T_right.x} ${T_right.y} L ${B_right.x} ${B_right.y} L ${B_bottom.x} ${B_bottom.y} Z`}
          fill={TEAL}
          fillOpacity="0.04"
          stroke={TEAL}
          strokeWidth="1.6"
          strokeLinejoin="round"
        />
        <Line from={T_left} to={B_left} />
        <Line from={T_bottom} to={B_bottom} />
        <Line from={T_right} to={B_right} />
        <Line from={B_left} to={B_bottom} />
        <Line from={B_bottom} to={B_right} />

        <g stroke={TEAL} strokeOpacity="0.35" strokeWidth="1">
          <path
            d={`M ${shrink(T_top, INNER).x} ${shrink(T_top, INNER).y} L ${shrink(T_right, INNER).x} ${shrink(T_right, INNER).y} L ${shrink(B_bottom, INNER).x} ${shrink(B_bottom, INNER).y} L ${shrink(T_left, INNER).x} ${shrink(T_left, INNER).y} L ${shrink(B_right, INNER).x} ${shrink(B_right, INNER).y} L ${shrink(B_bottom, INNER).x} ${shrink(B_bottom, INNER).y} L ${shrink(T_bottom, INNER).x} ${shrink(T_bottom, INNER).y} Z`}
          />
        </g>

        <Node cx={T_top.x} cy={T_top.y} r={6} delay="0s" />
        <Node cx={T_left.x} cy={T_left.y} r={6} delay="0.6s" />
        <Node cx={T_right.x} cy={T_right.y} r={6} delay="1.2s" />
        <Node cx={B_left.x} cy={B_left.y} r={6} delay="1.8s" />
        <Node cx={B_bottom.x} cy={B_bottom.y} r={6} delay="2.4s" />
        <Node cx={B_right.x} cy={B_right.y} r={6} delay="3s" />
      </g>

      {/* plane nodes */}
      <g>
        {plane.inner.map((corner, i) => (
          <Node key={i} cx={corner.x} cy={corner.y} delay={`${i * 0.5}s`} />
        ))}
        <Node
          cx={(plane.inner[2].x + plane.inner[3].x) / 2}
          cy={(plane.inner[2].y + plane.inner[3].y) / 2}
          delay="0.9s"
        />
        <Node
          cx={(plane.inner[1].x + plane.inner[2].x) / 2}
          cy={(plane.inner[1].y + plane.inner[2].y) / 2}
          delay="1.5s"
        />
      </g>

      {/* flow lines: outbox -> queue -> endpoint */}
      <Line
        from={T_top}
        to={queue}
        dashed
        className="flow-dash"
        strokeOpacity="0.55"
      />
      <Line
        from={queue}
        to={endpoint}
        dashed
        className="flow-dash"
        strokeOpacity="0.55"
      />
      <line
        x1={endpoint.x}
        y1={endpoint.y}
        x2={endpoint.x + 30}
        y2={endpoint.y + 17}
        stroke={TEAL}
        strokeWidth="1.5"
        className="flow-dash"
        markerEnd="url(#hr-arrow)"
      />

      {/* queue + endpoint nodes */}
      <Node cx={queue.x} cy={queue.y} r={9} delay="0.3s" />
      <Node cx={endpoint.x} cy={endpoint.y} r={9} delay="1.1s" />

      {/* animated packet */}
      <g>
        <circle r="6" fill={TEAL} opacity="0.9">
          <animateMotion
            dur="3.6s"
            repeatCount="indefinite"
            path={packetPath}
            keyPoints="0;0.5;1"
            keyTimes="0;0.45;1"
            calcMode="spline"
            keySplines="0.4 0 0.2 1; 0.4 0 0.2 1"
          />
        </circle>
        <circle r="14" fill="url(#hr-packet-glow)" opacity="0.7">
          <animateMotion
            dur="3.6s"
            repeatCount="indefinite"
            path={packetPath}
            keyPoints="0;0.5;1"
            keyTimes="0;0.45;1"
            calcMode="spline"
            keySplines="0.4 0 0.2 1; 0.4 0 0.2 1"
          />
        </circle>
      </g>

      {/* labels */}
      <g fontFamily="var(--font-mono)" fontSize="10" letterSpacing="1.6" fill="var(--hr-dim)">
        <text x={queue.x} y={queue.y - 18} textAnchor="middle">
          QUEUE
        </text>
        <text x={endpoint.x} y={endpoint.y + 34} textAnchor="middle">
          ENDPOINT
        </text>
        <text x={O.x} y={O.y + 168} textAnchor="middle">
          OUTBOX (YOUR DB)
        </text>
      </g>

      {/* status readout */}
      <g fontFamily="var(--font-mono)" fontSize="11" letterSpacing="0.04em">
        <text x={endpoint.x + 40} y={endpoint.y - 6} fill={TEAL}>
          <animate
            attributeName="opacity"
            values="0;1;1;0"
            keyTimes="0;0.7;0.9;1"
            dur="3.6s"
            repeatCount="indefinite"
          />
          200 OK
        </text>
      </g>
    </svg>
  );
}

/* --- section ------------------------------------------------------------ */

const chips = ["HMAC-SHA256", "At-least-once", "Idempotent publish", "Replay"];

export function Hero() {
  return (
    <section className="relative border-b border-dashed border-border">
      <CornerMarks top bottom />
      <div className="relative mx-auto grid max-w-[1280px] items-center gap-14 px-5 pt-10 pb-12 sm:px-8 md:pt-14 lg:grid-cols-[minmax(0,0.95fr)_minmax(0,1.2fr)] lg:gap-16 lg:px-14 lg:pt-16 lg:pb-20">
        <div className="max-w-[620px]">
          <p className="kicker rise">Webhook delivery for engineering teams</p>
          <h1 className="rise rise-1 mt-6 font-heading text-[34px] leading-[1.02] font-normal tracking-[-0.01em] text-balance sm:text-[42px] lg:text-[52px]">
            Webhook delivery you can{" "}
            <span className="font-pixel-line text-primary">trust.</span>
            <span className="mt-3 block text-[0.62em] leading-[1.1] text-muted-foreground">
              Publish once. We handle the rest.
            </span>
          </h1>
          <p className="rise rise-2 mt-7 max-w-[520px] text-[15px] leading-[1.75] text-muted-foreground">
            Cove accepts events over a signed API and delivers them to your
            endpoints with guaranteed delivery, automatic retries, cryptographic
            signatures, and a complete history you can replay at any time.
          </p>
          <div className="rise rise-3 mt-8 flex flex-wrap items-center gap-3">
            <Link
              href="#integrate"
              className={buttonVariants({ variant: "pill", size: "lg" })}
            >
              Start delivering
              <ArrowRight data-icon="inline-end" />
            </Link>
            <Link
              href="#integrate"
              className={buttonVariants({ variant: "outline-pill", size: "lg" })}
            >
              Read the docs
            </Link>
          </div>
          <div className="rise rise-4 mt-9 flex flex-wrap gap-2">
            {chips.map((chip) => (
              <Badge key={chip} variant="mono">
                {chip}
              </Badge>
            ))}
          </div>
        </div>

        <div className="flex justify-center lg:justify-end">
          <div className="w-full max-w-[540px]">
            <HeroArt />
            <ol className="mt-6 grid grid-cols-2 gap-x-6 gap-y-3 sm:grid-cols-4">
              {[
                { n: "1", t: "Publish", d: "One POST with an Idempotency-Key.", delay: "0s" },
                { n: "2", t: "Queue", d: "Committed to the outbox in one tx.", delay: "0.9s" },
                { n: "3", t: "Deliver", d: "Signed, retried, at-least-once.", delay: "1.8s" },
                { n: "4", t: "Replay", d: "Re-send any failed delivery.", delay: "2.7s" },
              ].map((step) => (
                <li
                  key={step.n}
                  className="step-item flex flex-col gap-1"
                  style={{ animationDelay: step.delay }}
                >
                  <span className="flex items-center gap-2 font-mono text-xs font-medium text-primary">
                    <span className="step-badge flex size-5 items-center justify-center rounded-sm border border-primary/40 bg-primary/10 text-[10px]">
                      {step.n}
                    </span>
                    {step.t}
                  </span>
                  <span className="text-xs leading-relaxed text-muted-foreground">
                    {step.d}
                  </span>
                </li>
              ))}
            </ol>
          </div>
        </div>
      </div>
    </section>
  );
}
