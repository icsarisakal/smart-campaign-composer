import { Bar, BarChart, CartesianGrid, Legend, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';

import { ink, series } from './format';

// GroupedBarChart compares a few groups (such as A/B variants) across categories,
// with a per-bar tooltip and a legend for the groups.
export default function GroupedBarChart({
    data,
    category,
    bars,
    format,
    height = 200,
}: {
    data: readonly object[];
    category: string;
    bars: { key: string; label: string }[];
    format: (value: number) => string;
    height?: number;
}) {
    return (
        <ResponsiveContainer width="100%" height={height}>
            <BarChart data={data} margin={{ top: 8, right: 16, bottom: 0, left: 0 }} barGap={2}>
                <CartesianGrid stroke={ink.grid} vertical={false} />
                <XAxis
                    dataKey={category}
                    tick={{ fill: ink.secondary, fontSize: 12 }}
                    tickLine={false}
                    axisLine={{ stroke: ink.grid }}
                />
                <YAxis
                    tickFormatter={format}
                    tick={{ fill: ink.secondary, fontSize: 12 }}
                    tickLine={false}
                    axisLine={false}
                    width={56}
                />
                <Tooltip
                    formatter={(value) => format(Number(value))}
                    cursor={{ fill: ink.grid, opacity: 0.4 }}
                    contentStyle={{ borderRadius: 6, borderColor: ink.grid, fontSize: 12 }}
                />
                {bars.length > 1 && <Legend wrapperStyle={{ fontSize: 12, color: ink.secondary }} />}
                {bars.map((bar, i) => (
                    <Bar
                        key={bar.key}
                        dataKey={bar.key}
                        name={bar.label}
                        fill={series[i]}
                        radius={[4, 4, 0, 0]}
                        maxBarSize={48}
                        isAnimationActive={false}
                    />
                ))}
            </BarChart>
        </ResponsiveContainer>
    );
}
