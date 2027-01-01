uniform sampler2D texture0, worldMap;
uniform vec4 sunSource, moonSource, flareSource;
in vec2 fragTexCoord;
out vec4 finalColor;

// Integrate the bright part of a moving flame over a wider area than the
// scatter on the glass. Bilinear taps overlap even on small, distant fires.
vec3 bloom() {
    vec2 stepUV = 1.94 / vec2(textureSize(texture0,0));
    vec3 glow = vec3(0.);
    for (int j=-3; j<=3; ++j) {
        for (int i=-3; i<=3; ++i) {
            vec2 p = vec2(i,j);
            vec4 light = texture(texture0,fragTexCoord+p*stepUV);
            vec3 tint = mix(vec3(1.,.55,.18), vec3(1.), smoothstep(.12,.7,light.b));
            glow += tint*light.a*exp(-.15*dot(p,p));
        }
    }
    // Ease into saturation when flames fill a magnified view.
    return 1.-exp(-.091*glow);
}

// Sample the actual disc in the scene. The sky has already been attenuated
// by clouds, and intervening silhouettes can cover part or all of a light.
float visibility(vec4 source, vec2 aspect, vec2 threshold) {
    vec2 res = vec2(textureSize(worldMap,0));
    float radius = lensRadiusAt((source.xy-.5)*res-windowRect.xy);
    vec2 border = min(source.xy,1.-source.xy)*aspect;
    float field = (1.-smoothstep(.92,1.,radius))*smoothstep(0.,.04,min(border.x,border.y));
    float sum = 0.;
    for (int j=-1; j<=1; ++j) {
        for (int i=-1; i<=1; ++i) {
            vec2 uv = source.xy + vec2(i,j)*source.z*.55/aspect;
            vec3 c = texture(worldMap,clamp(uv,.001,.999)).rgb;
            sum += smoothstep(threshold.x,threshold.y,dot(c,vec3(.35,.55,.10)));
        }
    }
    return field*sum/9.;
}

vec3 glare(vec4 source, vec3 tint, vec2 threshold) {
    if (source.w <= 0.) return vec3(0.);
    vec2 res = vec2(textureSize(worldMap,0));
    vec2 aspect = res/res.y;
    float power = source.w*visibility(source,aspect,threshold);
    vec2 axis = (source.xy-.5)*aspect;
    vec2 p = (fragTexCoord-.5)*aspect;
    vec2 d = p-axis;
    float r = length(d);
    float core = exp(-r/(.038+.72*source.z));
    float veil = .39/(1.+18.*r*r);
    float glint = .26*exp(-abs(d.x)*6.5-abs(d.y)*96.);
    // Weak internal reflections on the opposite side of the optical axis.
    float ghost = .10*(1.-smoothstep(.021,.055,length(p+.48*axis)));
    ghost += .055*(1.-smoothstep(.034,.12,length(p+1.23*axis)));
    return power*(tint*(.74*core+veil+glint)+tint.bgr*ghost);
}

void main() {
    vec3 light = bloom();
    light += glare(sunSource,vec3(1.,.85,.56),vec2(.72,.93));
    light += glare(moonSource,vec3(.52,.72,1.),vec2(.32,.75));
    light += glare(flareSource,vec3(1.,.71,.37),vec2(.36,.86));
    finalColor = vec4(light,1.);
}
