import type { MapSummary } from '../types'
import { WinRate } from './WinRate'

interface MapTableProps {
    summaries: MapSummary[]
}

export function MapTable({ summaries }: MapTableProps) {
    if (summaries.length === 0) {
        return <p>No map data available for this team.</p>
    }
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
                            <td><WinRate rate={summary.WinRate} /></td>
                        </tr>
                    ))}
                </tbody>
            </table>
    )
}