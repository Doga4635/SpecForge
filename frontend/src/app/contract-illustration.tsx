// An exploded contract stack. Keep the drawing independent of product data.
export function ContractIllustration() {
  return (
    <div className="relative flex items-center justify-center max-sm:overflow-hidden max-sm:pb-4">
      <svg
        aria-hidden="true"
        viewBox="0 0 460 270"
        className="w-full max-w-[500px] overflow-visible max-sm:max-h-40"
      >
        <defs>
          <pattern id="dots" width="16" height="16" patternUnits="userSpaceOnUse">
            <circle cx="2" cy="2" r="1" fill="var(--muted-foreground)" opacity=".32" />
          </pattern>
          <radialGradient id="halo">
            <stop stopColor="var(--primary)" stopOpacity=".24" />
            <stop offset="1" stopColor="var(--primary)" stopOpacity="0" />
          </radialGradient>
          <linearGradient id="plate" x2="1" y2="1">
            <stop stopColor="#b196ff" />
            <stop offset=".5" stopColor="#8054ed" />
            <stop offset="1" stopColor="#512aba" />
          </linearGradient>
          <path
            id="tile"
            d="M-94 -6 -12 -49 Q0 -55 12 -49 L94 -6 Q105 0 94 6 L12 49 Q0 55 -12 49 L-94 6 Q-105 0 -94 -6Z"
          />
          <linearGradient id="fade">
            <stop stopColor="white" stopOpacity="0" />
            <stop offset=".5" stopColor="white" />
          </linearGradient>
          <mask id="pattern-mask">
            <rect width="600" height="500" x="-100" y="-100" fill="url(#fade)" />
          </mask>
        </defs>
        <rect
          x="-100"
          y="-100"
          width="600"
          height="500"
          fill="url(#dots)"
          mask="url(#pattern-mask)"
        />
        <ellipse cx="220" cy="145" rx="260" ry="180" fill="url(#halo)" />
        <g transform="translate(220 135)">
          <g stroke="var(--highlight)" strokeWidth="1.2" fill="none">
            <path
              opacity=".5"
              d="M-55 0 -153 -52H-198 M-75 23 -149 62H-202 M75 -10 162 -56H214 M55 16 163 73H203"
            />
            <path
              strokeDasharray="4 5"
              opacity=".6"
              d="M-101 0H-167 M101 0H184 M0 40V112 M0 -45V-110"
            />
            {[
              [-153, -52],
              [-149, 62],
              [162, -56],
              [163, 73],
              [-167, 0],
              [184, 0],
            ].map(([cx, cy]) => (
              <circle key={cx} cx={cx} cy={cy} r="3.5" fill="var(--card)" />
            ))}
          </g>
          {[48, 8, -32].map((y, i) => (
            <g key={y} transform={`translate(0 ${y})`} strokeWidth="1.4">
              <use href="#tile" y="9" fill={i === 2 ? "#4925ae" : "#21194c"} stroke="#8865ed" />
              <use
                href="#tile"
                fill={i === 2 ? "url(#plate)" : "#302665"}
                stroke={i === 2 ? "#d3c0ff" : "#a98aff"}
              />
              {i !== 2 && <use href="#tile" transform="scale(.86)" stroke="#8055ee" fill="none" />}
              <path d="M57 25l10 -5" stroke="var(--accent)" strokeWidth="3" strokeLinecap="round" />
            </g>
          ))}
          <g
            transform="translate(0 -33) scale(1 .62) rotate(45)"
            fill="none"
            stroke="white"
            strokeWidth="6"
            strokeLinecap="round"
            strokeLinejoin="round"
          >
            <path d="M-18 -22 Q-28 -22 -28 -12 T-38 0 Q-28 0 -28 12 T-18 22 M18 -22 Q28 -22 28 -12 T38 0 Q28 0 28 12 T18 22" />
            <path d="M6 -19 -6 19" />
          </g>
        </g>
      </svg>
    </div>
  );
}
