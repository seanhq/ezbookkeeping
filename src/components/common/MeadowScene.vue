<template>
    <svg class="meadow" :class="season" aria-hidden="true" focusable="false" xmlns="http://www.w3.org/2000/svg" preserveAspectRatio="xMidYMid slice" viewBox="0 0 400 230">
        <defs>
            <linearGradient :id="uid + 's'" x2="0.1" y2="1">
                <stop stop-color="var(--sky, #8fc7c2)"/>
                <stop offset=".5" stop-color="var(--horizon, #ffe5a8)"/>
                <stop offset="1" stop-color="#ffc989"/>
            </linearGradient>
            <linearGradient :id="uid + 'v'">
                <stop stop-color="var(--veil, #ffedc5)"/>
                <stop offset=".32" stop-color="var(--veil, #ffedc5)" stop-opacity=".9"/>
                <stop offset=".74" stop-color="var(--veil, #fff2ce)" stop-opacity="0"/>
            </linearGradient>
            <linearGradient :id="uid + 'f'" x2="0" y2="1">
                <stop stop-color="var(--veil, #ffebba)" stop-opacity="0"/>
                <stop offset="1" stop-color="var(--veil, #ffebba)"/>
            </linearGradient>
            <filter :id="uid + 'p'">
                <feTurbulence baseFrequency=".56" numOctaves="3" stitchTiles="stitch"/>
            </filter>
            <g :id="uid + 't'">
                <path stroke="#78502c" stroke-width="3" d="M0 0v-26"/>
                <path fill="#49654a" d="M-12-13Q-14-26-7-33Q-7-51 2-48T10-29Q19-8 0-8Z"/>
                <path fill="var(--leaf)" d="M-12-14q-2-12 5-19q0-20 11-14l2 16-5-2-3 11-5-2Z"/>
            </g>
        </defs>
        <rect width="400" height="230" :fill="'url(#' + uid + 's)'"/>
        <circle cx="264" cy="66" r="29" fill="#fff7cf"/>
        <path class="clouds" fill="#fff9e6" d="M60 70q4-10 22-13q6-18 20-15q28-46 57-8q22-4 30 15q18 0 26 14l28 3ZM300 38q8-11 18-9q5-16 21-11q12-27 36-16l25 3v30Z"/>
        <path class="clouds" fill="#d7dcc7" d="M100 65q28-30 50-13q13-5 23 6l26 5zm226-29q18-14 27-9q13-18 35-9l12 15Z"/>
        <path stroke="#6d6451" stroke-width="1.6" fill="none" d="M202 33q7-2 10 4q2-7 9-7m-2 15q4-2 7 2q1-5 6-6"/>
        <path fill="#84a597" d="M0 121L174 80 210 98 248 84 279 99 336 70 358 78 400 52V230H0Z"/>
        <path fill="#748956" d="M0 127Q80 68 209 114T400 83V230H0Z"/>
        <path fill="var(--grass)" d="M0 154Q180 148 284 119Q350 100 400 119V230H0Z"/>
        <use :href="'#' + uid + 't'" x="350" y="113"/>
        <use :href="'#' + uid + 't'" x="371" y="110"/>
        <use :href="'#' + uid + 't'" x="276" y="127"/>
        <path fill="#ffe4a4" d="M292 124V97l14-18 14 16v27Z"/>
        <path fill="#c99762" d="M320 95h29v24l-29 3Z"/>
        <path fill="#90513c" d="M328 84V70h7v15z"/>
        <path fill="#b44727" d="M285 99l20-24 35 3 15 20-35 2-15-19-15 18Z"/>
        <path fill="#de7041" d="M305 75l35 3 13 17-33 1Z"/>
        <path fill="var(--windows, #624435)" d="M301 124v-16h8v15zm1-27v-7h6v7zm24 17v-10h6v10zm12-1v-10h6v10Z"/>
        <path class="smoke" fill="#fff8db" opacity=".73" d="M331 68q-6-6 2-12t12-7q11-11 22-6-13 0-15 9t-13 8Z"/>
        <path fill="#ffe0a1" d="M303 124q-40 13 2 22t-68 58l69-1q58-53 8-61t-8-18"/>
        <path fill="#8c9b43" d="M400 117q-41 14-57 48t-44 65h101Z"/>
        <use :href="'#' + uid + 't'" transform="translate(393 145) scale(1.6)"/>
        <path fill="var(--field)" d="M0 136q301 0 400 94H0Z"/>
        <path :fill="'url(#' + uid + 'v)'" d="M0 0h400v230H0z"/>
        <path class="shade" fill="#241e26" d="M0 0H400V230H0Z"/>
        <path :fill="'url(#' + uid + 'f)'" d="M0 133h400v97H0z"/>
        <g class="lights" fill="#fff6c4">
            <circle cx="363" cy="151" r="3"/>
            <circle cx="380" cy="165" r="4"/>
            <circle cx="349" cy="175" r="2"/>
            <circle cx="392" cy="158" r="2"/>
        </g>
        <path class="stars" fill="#ffdb76" d="M302 97v-7h6v7zm24 17v-10h6v10zm12-1v-10h6v10Z"/>
        <path class="stars" stroke="#fff6b6" stroke-width="2" stroke-linecap="round" d="M174 19h.1M241 16h.1M300 50h.1M309 12h.1M218 68h.1M384 43h.1"/>
        <rect width="400" height="230" :filter="'url(#' + uid + 'p)'" opacity=".11" style="mix-blend-mode:multiply"/>
    </svg>
</template>

<script setup lang="ts">
import { useId } from 'vue';

const uid = useId();
const season = ['winter', 'spring', 'summer', 'autumn'][Math.floor(((new Date().getMonth() + 1) % 12) / 3)];
</script>

<style scoped>
.meadow {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    pointer-events: none;
    z-index: -1;
    --grass: #c6bd5f;
    --leaf: #84934b;
    --field: #d7ab50;
}

.spring { --grass: #c7d578; --leaf: #a9c85b; --field: #eab798; }
.autumn { --grass: #dbac5b; --leaf: #c76838; --field: #db924d; }
.winter { --grass: #f9ecd1; --leaf: #abc5b8; --field: #f8e7c2; }

.shade, .stars { display: none; }
:is(.dark, .v-theme--dark) .shade { display: block; opacity: 0.42; }

:is(.dark, .v-theme--dark) .meadow {
    --sky: #142343;
    --horizon: #766183;
    --veil: #241e26;
    --windows: #ffdf7b;
}

:is(.dark, .v-theme--dark) .clouds { opacity: 0.12; }
:is(.dark, .v-theme--dark) .stars { display: block; }

@media (prefers-reduced-motion: no-preference) {
    .clouds { animation: glide 22s ease-in-out infinite alternate; }
    .smoke { animation: rise 6s ease-out infinite; }
    .lights { animation: glow 4s ease-in-out infinite alternate; }
}

@keyframes glide { to { transform: translateX(13px); } }
@keyframes rise {
    from { opacity: 0; transform: translateY(2px); }
    35% { opacity: 0.7; }
    to { opacity: 0; transform: translate(8px, -9px); }
}
@keyframes glow { to { opacity: 0.3; } }
</style>
