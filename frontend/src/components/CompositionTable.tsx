import type { CompositionSummary } from '../types'
import { formatAgentName } from '../utils'
import { WinRate } from './WinRate'
import { useState } from 'react'

interface CompositionTableProps {
    summaries: CompositionSummary[]
}

export function CompositionTable({ summaries }: CompositionTableProps) {

    const [mapFilter, setMapFilter] = useState("all")

    const mapNames = [...new Set(summaries.map(summary => summary.MapName))].sort()

    const filteredSummaries = summaries.filter(
        summary => mapFilter === "all" || summary.MapName === mapFilter
    )
    
    if (summaries.length === 0) {
        return <p>No composition data available for this team.</p>
    }
    return (
        <>
            <label>
                Map:{" "}
                <select value={mapFilter} onChange={event => setMapFilter(event.target.value)}>
                    <option value="all">All Maps</option>

                    {mapNames.map(name => (
                        <option key={name} value={name}>{name}</option>
                    ))}
                </select>
            </label>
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
                        {filteredSummaries.map(summary => (
                            <tr key={`${summary.MapName}-${summary.Agents.join(",")}`}>
                                <td>{summary.MapName}</td>
                                <td>{summary.Agents.map(formatAgentName).join(", ")}</td>
                                <td>{summary.Played}</td>
                                <td>{summary.Wins}</td>
                                <td>{summary.Losses}</td>
                                <td><WinRate rate={summary.WinRate} /></td>
                            </tr>
                        ))}
                    </tbody>
                </table>
        </>
    )
}