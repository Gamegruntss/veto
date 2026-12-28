import type { CompositionSummary } from '../types'
import { formatAgentName } from '../utils'

interface CompositionTableProps {
    summaries: CompositionSummary[]
}

export function CompositionTable({ summaries }: CompositionTableProps) {
    return (
        <table>
                <thead>
                    <tr>
                        <th>Map</th>
                        <th>Composition</th>
                        <th>Played</th>
                        <th>Wins</th>
                        <th>Losses</th>
                        <th>Win Rate</th>
                    </tr>
                </thead>

                <tbody>
                    {summaries.map(summary => (
                        <tr key={`${summary.MapName}-${summary.Agents.join(",")}`}>
                            <td>{summary.MapName}</td>
                            <td>{summary.Agents.map(formatAgentName).join(", ")}</td>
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