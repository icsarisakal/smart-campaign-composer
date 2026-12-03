import { CartesianGrid, Legend, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';

import { formatNumber, ink, series } from './format';

export interface SeriesSpec {
    key: string;
    label: string;
}

// TimeSeriesChart draws counts over time on one axis: 2px lines, a recessive grid,
// a crosshair tooltip, and a legend once there are two series or more.
export default function TimeSeriesChart({
    data,
    x,
    lines,
    formatX,
    formatY = formatNumber,
    height = 220,
}: {
    data: readonly object[];
    x: string;
    lines: SeriesSpec[];
    formatX: (value: string) => string;
    formatY?: (value: number) => string;
    height?: number;
}) {
    return (
        <ResponsiveContainer width="100%" height={height}>
            <LineChart data={data} margin={{ top: 8, right: 16, bottom: 0, left: 0 }}>
                <CartesianGrid stroke={ink.grid} vertical={false} />
                <XAxis
                    dataKey={x}
                    tickFormatter={formatX}
                    tick={{ fill: ink.secondary, fontSize: 12 }}
                    tickLine={false}
                    axisLine={{ stroke: ink.grid }}
                    minTickGap={24}
                />
                <YAxis
                    allowDecimals={false}
                    tickFormatter={formatY}
                    tick={{ fill: ink.secondary, fontSize: 12 }}
                    tickLine={false}
                    axisLine={false}
                    width={56}
                />
                <Tooltip
                    labelFormatter={(value) => formatX(typeof value === 'string' ? value : '')}
                    formatter={(value) => formatY(Number(value))}
                    contentStyle={{ borderRadius: 6, borderColor: ink.grid, fontSize: 12 }}
                />
                {lines.length > 1 && (
                    <Legend iconType="plainline" wrapperStyle={{ fontSize: 12, color: ink.secondary }} />
                )}
                {lines.map((line, i) => (
                    <Line
                        key={line.key}
                        type="monotone"
                        dataKey={line.key}
                        name={line.label}
                        stroke={series[i]}
                        strokeWidth={2}
                        dot={false}
                        activeDot={{ r: 4 }}
                        isAnimationActive={false}
                    />
                ))}
            </LineChart>
        </ResponsiveContainer>
    );
}
