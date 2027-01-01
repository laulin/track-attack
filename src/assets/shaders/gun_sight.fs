uniform sampler2D texture0, wearMap, lightMap;
in vec2 fragTexCoord;
out vec4 finalColor;

vec3 sceneColor(vec2 ray, float r) {
    if (lensShape.x != 2. || r <= lensShape.z || r > 1.) return texture(texture0, fragTexCoord).rgb;
    // Barrel distortion grows quadratically outside the calibrated field.
    // The red and blue rays diverge by about one pixel each at 720p.
    float edge = r - lensShape.z;
    vec2 bend = ray * (edge * edge / r);
    vec2 uv = fragTexCoord + bend;
    vec2 fringe = .09 * bend;
    return vec3(texture(texture0, uv + fringe).r,
                texture(texture0, uv).g,
                texture(texture0, uv - fringe).b);
}

vec3 scatteredLight() {
    // A soft core and a wider halo from the reduced highlight image.
    vec2 d = 2.1 / vec2(textureSize(lightMap, 0));
    vec3 broad = texture(lightMap, fragTexCoord+d).rgb
               + texture(lightMap, fragTexCoord-d).rgb
               + texture(lightMap, fragTexCoord+vec2(d.x,-d.y)).rgb
               + texture(lightMap, fragTexCoord+vec2(-d.x,d.y)).rgb;
    return .44*texture(lightMap, fragTexCoord).rgb + .14*broad;
}

vec3 throughLens() {
    if (lensShape.x == 0.) return texture(texture0, fragTexCoord).rgb;
    vec2 res = vec2(textureSize(texture0, 0));
    vec2 p = gl_FragCoord.xy - .5*res - windowRect.xy;
    vec2 size = windowRect.zw;
    float radius = lensRadiusAt(p);
    vec2 st;
    bool goggles = lensShape.x == 4.;
    if (goggles) {
        // The commander's goggles have no visible rim. Keep the marks
        // fixed to the eye as the roof gun comes up to the shoulder.
        size = .5*res;
        st = vec2(.5) - .96*p/max(res.x,res.y);
    } else if (lensShape.x == 3.) {
        // The periscope has clipped corners and a different width on each chassis.
        st = vec2(.5,.32) + .48*p/size.x;
    } else {
        // The binoculars share one continuous field across the overlapping discs.
        st = lensShape.x == 1. ? vec2(.5,.64) + .48*p/(size.x+lensShape.y)
                              : vec2(.5) + .41*vec2(-p.y,p.x)/size.x;
    }
    vec3 scene = sceneColor(p/res, radius);
    if (radius > 1.) return scene;
    vec3 rgb = scene;
    vec3 wear = texture(wearMap, st).rgb;
    vec3 glow = scatteredLight();
    float light = dot(glow, vec3(.30,.60,.10));
    // Keep the sight line clean. Dust collects near the frame, catching
    // light against shadows and showing up in silhouette against the sky.
    float rim = smoothstep(.50, 1., radius);
    float distanceFromCenter = length(p/size);
    float field = smoothstep(.14, .87, distanceFromCenter);
    float exposure = goggles ? .82 : (.045+.955*field)*(.53+.62*rim);
    float dirt = (.34*wear.r + .10*wear.b) * exposure;
    float scratch = wear.g * exposure * .72;
    rgb *= 1. - dirt - .085*scratch - .07*rim;
    rgb += vec3(.94,.91,.80)*gradeParams.y*(.14*dirt + .18*scratch);
    rgb += glow * (.055+.16*field+.46*dirt+.52*scratch) * (1.-rgb);
    rgb += light * (.095*wear.b*exposure + .17*scratch);
    if (goggles) return mix(scene, rgb, .44*smoothstep(.30, .91, distanceFromCenter));
    return rgb;
}

void main() {
    finalColor = vec4(expose(throughLens(),fragTexCoord), 1.);
}
