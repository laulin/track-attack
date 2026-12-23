uniform sampler2D texture0;
uniform float daylight;
in vec2 fragTexCoord;
in vec4 fragColor;
out vec4 finalColor;

// Pick a position and size for water left in each strip of glass.
vec3 deposit(float row, float phase) {
    vec3 n = fract(vec3(row, phase, row) * vec3(.1031, .1030, .0973));
    n += dot(n, n.yzx + 33.33);
    return fract((n.xxy + n.yzz) * n.zyx);
}

void main() {
    // Each sprite carries a path phase, trail length, radius and opacity.
    vec2 resolution = vec2(textureSize(texture0, 0));
    vec2 uv = gl_FragCoord.xy / resolution;
    float phase = fragColor.r * 37.;
    float trail = fragColor.g * 24.;
    float radius = fragColor.b * 16.;
    vec2 p = (fragTexCoord - vec2(.5, 1.)) * vec2(4., 3.4 + trail);
    p.y += 1.7;

    // The path is fixed to the glass. The head slides along it without
    // displacing water that has already been left behind.
    float y = uv.y * 720.;
    float run = smoothstep(0., 4., trail);
    p.x -= run * (.42*sin(y*.048+phase) + .13*sin(y*.118-phase));
    float behind = max(-p.y, 0.);
    vec2 q = p;
    q.y *= .95 - .24*run;
    q.x *= 1. + min(behind, 1.)*.22*run;

    // The thin film behind a sliding drop spreads and flattens quickly.
    float wake = run * (1. - smoothstep(.45, 1., behind / max(trail, .01)));
    float width = .66 + .14*sin(y*.24+phase);
    float film = wake * smoothstep(.9, 1.5, behind) * (1. - smoothstep(1.5, 5., behind))
                      * (1. - smoothstep(.1, width, abs(p.x)));

    // Only scattered beads retain a curved surface. Sample their centres
    // in glass coordinates so they stay put as the main drop moves on.
    float size = 1.;
    float strength = 1.;
    if (behind > 1.55) {
        if (wake == 0. || abs(p.x) > 1.) discard;
        const float spacing = 18.;
        float row = y / spacing;
        vec3 seed = deposit(floor(row), phase);
        size = .15 + .21*seed.z;
        float dy = (mix(.24, .76, seed.y) - fract(row)) * spacing;
        q = vec2(p.x - .58*(seed.x-.5), dy/radius) / size;
        strength = wake * smoothstep(1.55, 2.45, behind) * smoothstep(.05, .72, seed.z) * .88;
    }
    float d = dot(q,q);
    float bead = strength * (1. - smoothstep(.66, 1.16, d));
    float coverage = max(bead, film*.45);
    if (coverage < .005) discard;

    // Refract the scene under the meniscus and catch light from the sky.
    vec2 normal = mix(vec2(p.x, 0.), q*size, bead);
    vec2 ray = vec2(-normal.x, normal.y) * (radius * resolution.y / 720.) / resolution;
    vec3 refracted = texture(texture0, clamp(uv + ray*(2.+2.5*bead), .001, .999)).rgb;
    float rim = smoothstep(.28, .96, d);
    vec2 glint = q + vec2(.29,.44);
    float shine = exp(-24.*dot(glint,glint))*.74
                + smoothstep(.32,.85,q.y)*.45 + rim*.13;
    vec3 color = refracted * (1.-bead*(.10+.47*rim) - .17*film);
    color += vec3(.82,.92,1.) * (.23+.77*daylight) * (shine*bead + (.16-.26*p.x)*film);
    finalColor = vec4(color, coverage*fragColor.a);
}
