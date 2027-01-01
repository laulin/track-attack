// Filter ID, daylight, rainfall and winter flag.
uniform vec4 gradeParams;
uniform float grainFrame;

// Integer noise keeps the grain independent of the combat random stream.
float grainAt(vec2 xy, float frame) {
    uvec3 p = uvec3(xy, frame);
    uint v = p.x * 1597334677u ^ p.y * 3812015801u ^ p.z * 2798796415u;
    v ^= v >> 16;
    v *= 0x7feb352du;
    v ^= v >> 15;
    v *= 0x846ca68bu;
    v ^= v >> 16;
    return float(v) * (1.0/4294967296.) - .5;
}

// Work in the same display space as the sky and terrain shaders.
vec3 grade(vec3 rgb, vec2 uv) {
    if (gradeParams.x == 0.) return rgb;
    float day = gradeParams.y, rain = gradeParams.z, winter = gradeParams.w;
    float y = dot(rgb, vec3(.24, .66, .10));
    // Keep hot colours and tracer rounds distinct from soil and khaki.
    float hot = smoothstep(.18, .50, rgb.r-rgb.b) * smoothstep(.50, .90, rgb.r);
    float green = smoothstep(.02, .18, rgb.g-rgb.b) * (1.-smoothstep(.0, .13, rgb.r-rgb.g));
    float high = smoothstep(.27, .83, y);
    float mid = 4.*y*(1.-y);
    float lit = day*(1.-.78*rain);
    vec3 shadow, highlight;
    float chroma, density, toe, contrast, vignette, grain;
    if (gradeParams.x == 1.) {
        // Ash
        shadow = vec3(-.026, .006, .028);
        highlight = vec3(-.018, .001, .012);
        chroma=.32; density=.039; toe=.021; contrast=.26; vignette=.115; grain=.060;
    } else if (gradeParams.x == 2.) {
        // Iron
        shadow = vec3(-.013, .008, .003);
        highlight = vec3(.053, .002, -.046);
        chroma=.55; density=.084; toe=.013; contrast=.24; vignette=.164; grain=.058;
    } else {
        // Front
        shadow = vec3(-.014, .005, .014);
        highlight = vec3(.014, .002, -.012);
        chroma=.53; density=.061; toe=.016; contrast=.17; vignette=.095; grain=.039;
    }
    vec3 tint = mix(shadow, highlight, high) * smoothstep(.0, .20, y);
    float saturation = mix(.70, chroma, day) * (1.-.25*green);
    float t = y + toe*(1.-y)*mix(.25, 1., day);
    t += lit * mix(.36, 1., smoothstep(0., .39, y)) * (contrast*(y-.5)*mid - density*mid - .025*green - .046*high);
    t += (1.-lit)*mid*.008;
    vec3 color = t + (rgb-y)*saturation + tint*mix(.24, 1., day)*(1.-winter*.32);
    color = mix(color, rgb, .77*hot);
    vec2 offset = 2.*uv-1.;
    color *= 1.-vignette*smoothstep(.22, 2.1, dot(offset, offset))*(.45+.55*day);

    // Combine fine and two-pixel grain, strongest in the midtones.
    vec2 px = gl_FragCoord.xy;
    float noise = grainAt(px, grainFrame) + .64*grainAt(floor(px*.5), grainFrame+117.);
    return color + noise*grain*(.28+.72*mid)*(.6+.4*day);
}

// Keep the luminous veil continuous across the image and refracting raindrops.
uniform sampler2D glareMap;
vec3 expose(vec3 color, vec2 uv) {
    vec3 rgb = grade(color, uv);
    vec3 glare = texture(glareMap, uv).rgb;
    return rgb + glare*(1.-rgb);
}
