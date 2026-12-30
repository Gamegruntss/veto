import { useState, useEffect } from 'react'
import type { MapSummary, VetoSummary, CompositionSummary, CoverageSummary } from './types'
import { fetchMapSummaries, fetchVetoSummaries, fetchCompositionSummaries, fetchCoverageSummary } from './api'
import { MapTable } from './components/MapTable'
import { VetoTable } from './components/VetoTable'
import { CompositionTable } from './components/CompositionTable'
import { teams } from './teams'
import type { Region } from './teams'
import { CoveragePanel } from './components/CoveragePanel'
import './App.css'


function App() {
    const [teamID, setTeamID] = useState<string>("97")
    const [mapSummaries, setMapSummaries] = useState<MapSummary[]>([])
    const [vetoSummaries, setVetoSummaries] = useState<VetoSummary[]>([])
    const [compositionSummaries, setCompositionSummaries] = useState<CompositionSummary[]>([])
    const [status, setStatus] = useState<"loading" | "success" | "error">("loading")
    const [coverage, setCoverage] = useState<CoverageSummary | null>(null)
    useEffect(() => {
        let cancelled = false

        Promise.all([
            fetchMapSummaries(teamID),
            fetchVetoSummaries(teamID),
            fetchCompositionSummaries(teamID),
            fetchCoverageSummary(teamID)
        ])
            .then(([maps, vetoes, compositions, coverageData]) => {
                if (cancelled) return

                setMapSummaries(maps)
                setVetoSummaries(vetoes)
                setCompositionSummaries(compositions)
                setCoverage(coverageData)
                setStatus("success")
            })
            .catch(error => {
                if (cancelled) return

                console.error(error)
                setStatus("error")
            })

        return () => {
            cancelled = true
        }
    }, [teamID])
    
    const [region, setRegion] = useState<Region>("Americas")
    function changeRegion(nextRegion: Region) {
        setRegion(nextRegion)

        const firstTeam = teams.find(team => team.region === nextRegion)

        if (firstTeam) {
            setTeamID(firstTeam.id)
        }
    }
    function changeTeam(nextTeamID: string) {
        if (nextTeamID === teamID) return

        setStatus("loading")
        setTeamID(nextTeamID)
    }

    const selectedTeam = teams.find(team => team.id === teamID)
    return (
        <main>
            <h1>Veto</h1>
            <nav className="region-nav">
                {(["Americas", "EMEA", "Pacific"] as Region[]).map(item => (
                    <button
                    key={item}
                    className={region === item ? "active" : ""}
                    aria-pressed={region === item}
                    onClick={() => changeRegion(item)}
                    >
                        {item}
                    </button>
                ))}
            </nav>
            <h2>{selectedTeam?.name} — 2026 Season</h2>
            <select value={teamID} onChange={event => changeTeam(event.target.value)}>
                {teams
                    .filter(team => team.region === region)
                    .map(team => (
                        <option key={team.id} value={team.id}>
                            {team.name}
                        </option>
                    ))}
            </select>
            {status === "loading" && <p>Loading statistics...</p>}

            {status === "error" && <p>Failed to retrieve statistics.</p>}

            {status === "success" && coverage && (
                <CoveragePanel coverage={coverage} />
            )}
            {status === "success" && (
                <div className="analytics-grid">
                    <section className="analytics-card">
                        <h2>Map Performance</h2>
                        <MapTable summaries={mapSummaries} />
                    </section>

                    <section className="analytics-card">
                        <h2>Map Vetoes</h2>
                        <VetoTable summaries={vetoSummaries} />
                    </section>

                    <section className="analytics-card composition-card">
                        <h2>Agent Compositions</h2>
                        <CompositionTable summaries={compositionSummaries} />
                    </section>
                </div>
            )}
            <footer className="site-footer">
                <p>
                    Data sourced from{" "}
                    <a href="https://grid.gg/riot-open-access/"
                    target="_blank"
                    rel="noopener noreferrer">
                        GRID Open Access
                    </a>.
                </p>
                <p>Veto is an independent, non-commercial student project.</p>
                <p>Not affiliated with or endorsed by Riot Games or GRID.</p>
            </footer>
        </main>
    )
}

export default App