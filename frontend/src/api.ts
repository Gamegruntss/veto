import type { MapSummary, VetoSummary, CompositionSummary, CoverageSummary } from "./types";

export function fetchMapSummaries(teamID: string) {
    return fetchTeamData<MapSummary[]>(teamID, "maps")
}

export function fetchVetoSummaries(teamID: string) {
    return fetchTeamData<VetoSummary[]>(teamID, "veto")
}

export function fetchCompositionSummaries(teamID: string) {
    return fetchTeamData<CompositionSummary[]>(teamID, "compositions")
}

export function fetchCoverageSummary(teamID: string) {
    return fetchTeamData<CoverageSummary>(teamID, "coverage")
}

async function fetchTeamData<T>(teamID: string, endpoint: string): Promise<T> {
    const response = await fetch(`/api/teams/${teamID}/${endpoint}`)

    if (!response.ok) {
        throw new Error(`Failed to retrieve ${endpoint} statistics`)
    }

    return await response.json()
}