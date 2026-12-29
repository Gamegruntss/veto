import type { VetoSummary } from '../types'

interface VetoTableProps {
    summaries: VetoSummary[]
}

export function VetoTable({ summaries }: VetoTableProps) {
    if (summaries.length === 0) {
        return <p>No veto data available for this team.</p>
    }
    return (
        <table>
            <thead>
                <tr>
                    <th>Map</th>
                    <th>Picked</th>
                    <th>Bans</th>
                    <th>First Bans</th>
                </tr>
            </thead>
            <tbody>
                {summaries.map(summary => (
                    <tr key={summary.Name}>
                        <td>{summary.Name}</td>
                        <td>{summary.Picks}</td>
                        <td>{summary.Bans}</td>
                        <td>{summary.FirstBans}</td>
                    </tr>
                ))}
            </tbody>
        </table>
    )
}