uniform sampler2D texture0;
uniform vec2 daylight; // Daylight and winter ground cover.
in vec2 fragTexCoord;
in vec4 fragColor; // Shape seed, wetness, metal and opacity.
out vec4 finalColor;

void main() {
    vec2 res = vec2(textureSize(texture0,0));
    vec2 offset = gl_FragCoord.xy-.5*res-windowRect.xy;
    vec2 p = (fragTexCoord-.5)*2.;
    float seed = fragColor.r*107.;
    float wet = fragColor.g;
    float metal = fragColor.b;

    // A dense irregular clod surrounded by a thin translucent film. The
    // individual lobes and satellite drops stay fixed as the glass moves.
    vec2 st = p + seed;
    float grit = noise(st*31.);
    float lumps = noise(st*4.)+.48*noise(st*10.)+.24*grit;
    float stretch = .68+.46*hash(vec2(seed,1.));
    float d = length(p*vec2(stretch,1./stretch));
    float clod = .27+.34*(lumps-.85)+.09*wet-d;
    float blur = .082+min(.13,fwidth(d));
    float mass = smoothstep(-blur,blur,clod);
    float film = .36*smoothstep(-.30,.05,clod);
    // Smaller grains thin out along the splash and break up at the edges.
    vec2 grid = st*6. + .38*vec2(lumps,noise(st*8.));
    vec2 id = floor(grid);
    vec2 grain = fract(grid)-.16-.68*vec2(hash(id),hash(id+8.));
    float radius = .31*pow(hash(id+3.),4.)*(1.-smoothstep(.32,.93,d));
    float drops = (1.-smoothstep(-.05,.23,length(grain)-radius))*smoothstep(.035,.13,radius);
    float specks = .52*smoothstep(.70,.97,grit)*smoothstep(.32,.62,lumps)*(1.-smoothstep(.24,.88,d));
    float opacity = max(mix(film,1.,mass),max(drops*.93,specks));
    opacity *= 1.-smoothstep(.84,1.,length(p));

    vec3 earth = mix(vec3(.32,.23,.145),vec3(.14,.093,.055),wet);
    earth = mix(earth,vec3(.49,.48,.44),daylight.y*.72);
    vec3 tint = mix(earth,vec3(.16,.15,.135),metal);
    vec3 scene = texture(texture0,gl_FragCoord.xy/res).rgb;
    float rim = max(4.*mass*(1.-mass),drops*(1.-drops));
    vec3 rgb = tint*(.51+.58*grit+.29*lumps)*(.27+.73*daylight.x);
    rgb += scene*(.09+.36*wet+.25*metal)*rim;
    if (lensRadiusAt(offset)>1.) discard;
    finalColor = vec4(rgb,opacity*fragColor.a);
}
