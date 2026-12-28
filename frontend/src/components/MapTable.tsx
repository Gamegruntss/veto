import type { MapSummary } from '../types'

interface MapTableProps {
    summaries: MapSummary[]
}

export function MapTable({ summaries }: MapTableProps) {
    return (
        <table>
                <thead>
                    <tr>
                        <th>Map</th>
                        <th>Played</th>
                        <th>Wins</th>
                        <th>Losses</th>
                        <th>Win Rate</th>
                    </tr>
                </thead>

                <tbody>
                    {summaries.map(summary => (
                        <tr key={summary.Name}>
                            <td>{summary.Name}</td>
                            <td>{summary.Played}</td>
                            <td>{summary.Wins}</td>
                            <td>{summary.Losses}</td>
                            <td>{summary.WinRate.toFixed(2)}%</td>
                        </tr>
                    ))}
                </tbody>
            </table>
    )
}