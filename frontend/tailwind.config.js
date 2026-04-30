/** @type {import('tailwindcss').Config} */
export default {
  content: ["./index.html", "./src/**/*.{js,ts,jsx,tsx}"],
  theme: {
    extend: {
      fontFamily: {
        serif: ['"Fraunces"', "ui-serif", "Georgia", "serif"],
        sans: ['"Inter"', "ui-sans-serif", "system-ui", "sans-serif"],
      },
      colors: {
        parchment: {
          50: "#fbf7f0",
          100: "#f5efe2",
          200: "#ece1c8",
          300: "#dcc8a0",
        },
        ink: {
          900: "#1f1a14",
          700: "#3a322a",
          500: "#6b6157",
          400: "#8a7f73",
        },
        accent: {
          600: "#b4571f",
          500: "#c97a3f",
          200: "#f0d3b8",
        },
      },
      boxShadow: {
        paper:
          "0 1px 0 rgba(31,26,20,.04), 0 8px 24px -12px rgba(31,26,20,.12)",
      },
    },
  },
  plugins: [],
};
