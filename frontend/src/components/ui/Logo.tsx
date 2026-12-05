/** The paper boat on its wave. The folds keep their paper colours in both themes. */
export function Logo({className = 'lb-lgb'}: {className?: string}) {
  return (
    <svg className={className} viewBox="4 9 92 83" aria-hidden="true">
      <g className="hull">
        <g transform="rotate(-3 50 60)">
          <path d="M6 50H94L80 58H20Z" fill="#7E705A" />
          <path d="M50 12L50 58L32 58Z" fill="#FDFBF5" />
          <path d="M50 12L68 58L50 58Z" fill="#CFC2A6" />
          <path d="M6 50L20 58L30 80Z" fill="#E3D8C2" />
          <path d="M94 50L80 58L70 80Z" fill="#BBAC8E" />
          <path d="M20 58H80L70 80H30Z" fill="#F6F0E2" />
          <path d="M34 58.6V79.6" stroke="#E08E78" strokeWidth="2.6" />
          <path
            d="M6 50H35.1L50 12L64.9 50H94L70 80H30Z"
            fill="none"
            stroke="#6F6250"
            strokeWidth="1.8"
            strokeLinejoin="round"
          />
        </g>
      </g>
      <path
        className="wv"
        d="M8 88q5-4 10 0t10 0t10 0t10 0t10 0t10 0t10 0t10 0"
        fill="none"
        strokeWidth="4.5"
        strokeLinecap="round"
        pathLength={100}
      />
    </svg>
  );
}
