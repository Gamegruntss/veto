import { useState, useEffect } from 'react'
import type { MapSummary, VetoSummary, CompositionSummary } from './types'
import { fetchMapSummaries, fetchVetoSummaries, fetchCompositionSummaries } from './api'
import { MapTable } from './components/MapTable'
import { VetoTable } from './components/VetoTable'
import { CompositionTable } from './components/CompositionTable'
import './App.css'

function App() {
  const [teamID, setTeamID] = useState<string>("97")
  const[mapSummaries, setMapSummaries] = useState<MapSummary[]>([])
    useEffect(() => {
      fetchMapSummaries(teamID)
          .then(data => setMapSummaries(data))
          .catch(error => console.error(error))
  }, [teamID])

  const[vetoSummaries, setVetoSummaries] = useState<VetoSummary[]>([])
      useEffect(() => {
      fetchVetoSummaries(teamID)
          .then(data => setVetoSummaries(data))
          .catch(error => console.error(error))
  }, [teamID])
  const[compositionSummaries, setCompositionSummaries] = useState<CompositionSummary[]>([])
      useEffect(() => {
      fetchCompositionSummaries(teamID)
          .then(data => setCompositionSummaries(data))
          .catch(error => console.error(error))
  }, [teamID])
    return (
        <main>
            <h1>Veto</h1>
            <select value={teamID} onChange={event => setTeamID(event.target.value)}>
                <option value="337">100 Thieves</option>
                <option value="96">G2</option>
                <option value="48457">KRÜ</option>
                <option value="1611">Leviatán</option>
                <option value="3412">LOUD</option>
                <option value="81">MIBR</option>
                <option value="97">NRG</option>
                <option value="1079">Sentinels</option>
            </select>
            <MapTable summaries={mapSummaries}/>
            <VetoTable summaries={vetoSummaries}/>
            <CompositionTable summaries={compositionSummaries}/>    
        </main>
    )
}

export default App