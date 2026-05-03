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
        /** Warm brown-charcoal scale: calm on parchment; 900 = titles, 800 = long body. */
        ink: {
          900: "#16130e",
          800: "#3d352d",
          700: "#4f453b",
          600: "#5e5348",
          500: "#6d6156",
          400: "#918374",
          300: "#b5a89a",
        },
        accent: {
          600: "#b4571f",
          500: "#c97a3f",
          450: "#cf8a4a",
          400: "#d9a068",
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
