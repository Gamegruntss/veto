export function formatAgentName(name: string): string {
    if (name === "kay/o") return "KAY/O"

    return name.charAt(0).toUpperCase() + name.slice(1)
}