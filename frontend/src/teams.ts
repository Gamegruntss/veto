export type Region = "Americas" | "EMEA" | "Pacific"

export interface Team {
    id: string
    name: string
    region: Region
}

export const teams: Team[] = [
    // Americas
    { id: "337", name: "100 Thieves", region: "Americas" },
    { id: "96", name: "G2", region: "Americas" },
    { id: "48457", name: "KRÜ", region: "Americas" },
    { id: "1611", name: "Leviatán", region: "Americas" },
    { id: "3412", name: "LOUD", region: "Americas" },
    { id: "81", name: "MIBR", region: "Americas" },
    { id: "97", name: "NRG", region: "Americas" },
    { id: "1079", name: "Sentinels", region: "Americas" },

    // EMEA
    { id: "1014", name: "BBL", region: "EMEA" },
    { id: "94", name: "Fnatic", region: "EMEA" },
    { id: "4245", name: "FUT", region: "EMEA" },
    { id: "43686", name: "Gentle Mates", region: "EMEA" },
    { id: "3554", name: "Karmine Corp", region: "EMEA" },
    { id: "173", name: "Team Heretics", region: "EMEA" },
    { id: "83", name: "Team Liquid", region: "EMEA" },
    { id: "90", name: "Vitality", region: "EMEA" },

    // Pacific
    { id: "3590", name: "FULL SENSE", region: "Pacific" },
    { id: "404", name: "Gen.G", region: "Pacific" },
    { id: "917", name: "Paper Rex", region: "Pacific" },
    { id: "3604", name: "RRQ", region: "Pacific" },
    { id: "335", name: "T1", region: "Pacific" },
    { id: "3415", name: "ZETA", region: "Pacific" },
]