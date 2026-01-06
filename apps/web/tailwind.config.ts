import type { Config } from 'tailwindcss';

const config: Config = {
  darkMode: ['class'],
  content: [
    './src/pages/**/*.{js,ts,jsx,tsx,mdx}',
    './src/components/**/*.{js,ts,jsx,tsx,mdx}',
    './src/app/**/*.{js,ts,jsx,tsx,mdx}',
  ],
  theme: {
  	extend: {
  		colors: {
  			primary: {
  				DEFAULT: '#2563eb',
  				foreground: '#ffffff'
  			},
  			secondary: {
  				DEFAULT: '#64748b',
  				foreground: '#ffffff'
  			},
  			success: '#22c55e',
  			error: '#ef4444',
  			warning: '#f59e0b',
  			background: '#ffffff',
  			surface: '#f8fafc',
  			foreground: '#0f172a',
  			muted: {
  				DEFAULT: '#64748b',
  				foreground: '#64748b'
  			},
  			border: '#e2e8f0',
  			input: '#e2e8f0',
  			ring: '#2563eb'
  		},
  		fontFamily: {
  			sans: [
  				'Inter',
  				'system-ui',
  				'sans-serif'
  			]
  		},
  		borderRadius: {
  			sm: '4px',
  			md: '8px',
  			lg: '12px',
  			full: '9999px'
  		},
  		animation: {
  			'spin-slow': 'spin 2s linear infinite',
  			'pulse-slow': 'pulse 3s cubic-bezier(0.4, 0, 0.6, 1) infinite',
  			'accordion-down': 'accordion-down 0.2s ease-out',
  			'accordion-up': 'accordion-up 0.2s ease-out'
  		},
  		keyframes: {
  			'accordion-down': {
  				from: {
  					height: '0'
  				},
  				to: {
  					height: 'var(--radix-accordion-content-height)'
  				}
  			},
  			'accordion-up': {
  				from: {
  					height: 'var(--radix-accordion-content-height)'
  				},
  				to: {
  					height: '0'
  				}
  			}
  		}
  	}
  },
  plugins: [],
};

export default config;
