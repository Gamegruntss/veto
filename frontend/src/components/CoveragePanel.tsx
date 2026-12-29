import type { CoverageSummary } from '../types'

function percentage(covered: number, total: number): string {
    return total === 0
        ? "N/A"
        : `${(covered / total * 100).toFixed(1)}%`
}

export function CoveragePanel({ coverage }: { coverage: CoverageSummary }) {
    return (
        <section className="coverage-panel">
            <h2>Data Coverage</h2>

            <div>
                <h3>Series Reliability</h3>
                <p>{coverage.TotalSeries} series retrieved</p>
                <p>{coverage.UnreliableSeries} potentially unreliable</p>
            </div>

            <div>
                <h3>Veto Coverage</h3>
                <p>{coverage.SeriesWithVetoData}/{coverage.TotalSeries} series</p>
                <p>{percentage(coverage.SeriesWithVetoData, coverage.TotalSeries)}</p>
            </div>

            <div>
                <h3>Composition Coverage</h3>
                <p>{coverage.MapsWithCompositionData}/{coverage.TotalMaps} maps</p>
                <p>{percentage(coverage.MapsWithCompositionData, coverage.TotalMaps)}</p>
            </div>
        </section>
    )
}