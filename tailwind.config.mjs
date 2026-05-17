/** @type {import('tailwindcss').Config} */
export default {
  content: ["./src/**/*.{astro,html,js,jsx,md,mdx,svelte,ts,tsx,vue}"],
  theme: {
    extend: {
      colors: {
        ink: "#171717",
        paper: "#f7f3ea",
        chalk: "#fffaf0",
        rail: "#26221c",
        copper: "#b65f2a",
        acid: "#c7f042",
        sea: "#126f77",
        plum: "#6b3f68"
      },
      fontFamily: {
        display: ["Fraunces", "Georgia", "serif"],
        body: ["Atkinson Hyperlegible", "Segoe UI", "sans-serif"],
        mono: ["JetBrains Mono", "Consolas", "monospace"]
      },
      boxShadow: {
        hard: "4px 4px 0 #171717",
        soft: "0 18px 50px rgba(23, 23, 23, 0.10)"
      }
    }
  },
  plugins: []
};
