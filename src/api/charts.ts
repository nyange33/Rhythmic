export interface Chart { id: string; title: string; tracks: string[]; }
const unavailable = (): never => { throw new Error("Чарты пока не поддерживаются backend API."); };
export async function getCharts(): Promise<Chart[]> { return unavailable(); }
export async function getChart(_id: string): Promise<Chart> { return unavailable(); }
