"use client";
import {
  Bar,
  BarChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
export default function CapacityChart({
  reserved,
  capacity,
}: {
  reserved: number;
  capacity: number;
}) {
  const data = [
    {
      name: "Production units",
      Reserved: reserved,
      Available: Math.max(0, capacity - reserved),
    },
  ];
  return (
    <figure aria-label={`${reserved} of ${capacity} production units reserved`}>
      <div aria-hidden="true" style={{ width: "100%", height: 110 }}>
        <ResponsiveContainer>
          <BarChart data={data} layout="vertical">
            <XAxis type="number" hide />
            <YAxis type="category" dataKey="name" hide />
            <Tooltip />
            <Bar
              dataKey="Reserved"
              stackId="a"
              fill="#d58a4c"
              isAnimationActive={false}
            />
            <Bar
              dataKey="Available"
              stackId="a"
              fill="#647b59"
              isAnimationActive={false}
            />
          </BarChart>
        </ResponsiveContainer>
      </div>
      <figcaption>
        {reserved} reserved · {capacity - reserved} available
      </figcaption>
    </figure>
  );
}
