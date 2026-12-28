import type { MapSummary, VetoSummary, CompositionSummary } from "./types";

export async function fetchMapSummaries(teamID: string): Promise<MapSummary[]>{
    const response = await fetch(`/api/teams/${teamID}/maps`)

    if (!response.ok){
        throw new Error("Failed to retrieve map statistics")
    }

    return await response.json()
}

export async function fetchVetoSummaries(teamID: string): Promise<VetoSummary[]>{
    const response = await fetch(`/api/teams/${teamID}/veto`)

    if (!response.ok){
        throw new Error("Failed to retrieve veto statistics")
    }

    return await response.json()
}

export async function fetchCompositionSummaries(teamID: string): Promise<CompositionSummary[]>{
    const response = await fetch(`/api/teams/${teamID}/compositions`)

    if (!response.ok){
        throw new Error("Failed to retrieve composition statistics")
    }

    return await response.json()
}