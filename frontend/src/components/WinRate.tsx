export function WinRate({ rate }: { rate: number }) {
    return (
        <div className="win-rate">
            <span>{rate.toFixed(2)}%</span>

            <div className="win-rate-track" aria-hidden="true">
                <div
                    className="win-rate-fill"
                    style={{
                        width: `${rate}%`,
                        backgroundColor: rate >= 50 ? "#4ade80" : "#f87171"
                    }}
                />
            </div>
        </div>
    )
}