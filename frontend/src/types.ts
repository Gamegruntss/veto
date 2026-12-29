
export interface MapSummary extends MapStats{
    Name: string
    Played: number
    WinRate: number
}

export interface VetoSummary extends VetoStats{
    Name: string
}

export interface CompositionSummary extends MapStats{
    MapName: string
    Agents: [string,string,string,string,string]
    Played: number
    WinRate: number
}

export interface CoverageSummary {
    TotalSeries: number
    UnreliableSeries: number
    SeriesWithVetoData: number
    TotalMaps: number
    MapsWithCompositionData: number
}

interface VetoStats{
    Picks: number
    Bans: number
    FirstBans: number
}

interface MapStats{
    Wins: number
    Losses: number
}
