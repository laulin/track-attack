uniform sampler2D cloudAtlas;

// 8 by 8 tiles of 64 cubed periodic noise, including wrap texels.
// R/B are smooth variations in humidity, G/A are cellular billows.
vec2 volume(vec3 p) {
    vec3 q=fract(p)*64.;
    float slice=floor(q.y);
    vec2 tile=vec2(mod(slice,8.),floor(slice/8.));
    vec4 pair=textureLod(cloudAtlas,(tile*65.+q.xz+.5)/520.,0.);
    return mix(pair.rg,pair.ba,fract(q.y));
}

float cloudBase() { return 720.-250.*weather.z-210.*climate.z; }
float cloudDepth() { return 530.+240.*weather.z+320.*climate.z; }

// Wind translates the whole bank. Smaller lobes rise and shear through it.
// The broad field also drives the light reaching terrain and water.
float cloudShape(vec3 p,float h) {
    vec2 bank=volume(p/5830.+vec3(.0,-elapsed*.00009,.0));
    p.xz=mat2(.8,.6,-.6,.8)*p.xz;
    vec2 lobe=volume(p/1770.+vec3(.36,-elapsed*.00054,.17));
    float base=mix(.17,.33,weather.z);
    float profile=.60*(1.-smoothstep(.0,base,h))
                 +.48*smoothstep(.29+.27*bank.r,1.,h);
    return .53*bank.r+.12*bank.g+.12*lobe.r+.23*lobe.g
          -.638+.39*weather.z-profile;
}
