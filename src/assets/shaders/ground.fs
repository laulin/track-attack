in vec3 albedo,worldPos;
flat in int surface;
in float rowCoord;
uniform vec4 burst, fires[4];
uniform vec2 shadowSlope;
uniform vec3 ambient;
uniform vec4 directLight;
uniform vec3 groundFog;
uniform float unitContrast;
uniform sampler2D nearDepth,farDepth,overheadDepth;
uniform vec4 nearMap,farMap,overheadMap;

// A tent filter with sub-texel weights avoids a crawling staircase on
// diagonal edges. Compare against the local receiver plane at each tap.
float shadeAt(sampler2D field,vec4 grid,vec2 pos,vec3 n) {
    vec2 uv=(pos-grid.xy)/grid.z+.5;
    vec2 px=uv*vec2(textureSize(field,0));
    vec2 f=fract(px)-.5;
    vec2 slope=-n.xz/max(.16,n.y+dot(n.xz,shadowSlope));
    float bias=.027+grid.w*.15;
    float sum=0.;
    for(int y=-1;y<=1;y++) for(int x=-1;x<=1;x++){
        vec2 shift=vec2(x,y)-f;
        vec2 weight=1.5-abs(shift);
        float h=38.-40.*texelFetch(field,ivec2(px)+ivec2(x,y),0).r;
        float offset=dot(shift*grid.w,slope);
        sum+=weight.x*weight.y*step(worldPos.y+offset+bias,h);
    }
    return sum / ((2.5-abs(f.x))*(2.5-abs(f.y)));
}
float edge(vec2 pos,vec4 grid){
    vec2 d=abs(pos-grid.xy);
    return smoothstep(.36,.485,max(d.x,d.y)/grid.z);
}
float shadow(vec3 n){
    if(nearMap.z==0. || worldPos.y < -2.) return 0.;
    vec2 pos=worldPos.xz-shadowSlope*worldPos.y;
    float blend=edge(pos,nearMap);
    float fade=edge(pos,farMap);
    float a=0., b=0.;
    if(blend<1.) a=shadeAt(nearDepth,nearMap,pos,n);
    if(blend>0. && fade<1.) b=shadeAt(farDepth,farMap,pos,n);
    return mix(a,b,blend)*(1.-fade);
}

// Nearby roofs, tracks and vegetation obstruct skylight even under cloud.
// Sample the vertical height field in metres, independent of screen zoom.
float occlusion(vec3 n) {
    if(overheadMap.z==0. || worldPos.y < -2.) return 0.;
    float fade=edge(worldPos.xz,overheadMap);
    if(fade>=1.) return 0.;
    vec2 uv=(worldPos.xz-overheadMap.xy)/overheadMap.z+.5;
    vec2 dir=vec2(1.,0.);
    float result=0.;
    for(int i=0;i<12;i++){
        float r=.19+.088*float(i);
        vec2 offset=dir*r;
        float h=38.-40.*textureLod(overheadDepth,uv+offset/overheadMap.z,0.).r-worldPos.y;
        vec3 delta=vec3(offset.x,h,offset.y);
        float facing=max(0.,dot(n,delta)-.085);
        result+=facing*inversesqrt(dot(delta,delta))*(1.-smoothstep(3.,11.,h));
        dir=mat2(-.73737,.67549,-.67549,-.73737)*dir;
    }
    return clamp(result/12.,0.,1.)*(1.-fade);
}

// World-space depressions fill from the centre out. Even in the dry
// phase their contours never move with the floating camera origin.
float poolMask(vec2 p,float depth,float dist) {
    vec2 q=mat2(.84,.54,-.54,.84)*p;
    float basin=.57*noise(q*vec2(.31,.52))+.31*noise(p*.96)+.12*noise(p*3.1);
    float level=.92-.33*depth;
    float width=.022+.06*smoothstep(14.,90.,dist);
    return smoothstep(level-width,level+width,basin)*smoothstep(.02,.23,depth)
           *(1.-smoothstep(66.,145.,dist));
}

// One expanding ring per cell. Fade before the ring reaches the border.
vec2 rings(vec2 p) {
    vec2 cell=floor(p);
    float seed=hash(cell);
    float age=fract(elapsed*1.65+seed);
    vec2 d=fract(p)-.5-.24*(vec2(seed,hash(cell+7.))-.5);
    float r=length(d),x=(r-.36*age)*49.;
    return d/max(.001,r)*sin(x)*exp(-abs(x)*.64)*(1.-age);
}

// Project two heights of the same volume onto sunlit surfaces. Skip the
// small-scale erosion here to keep distant shadows soft and inexpensive.
float cloudShade(vec3 point,vec3 ray) {
    vec2 slope=ray.xz/max(.055,ray.y);
    vec3 p=point+vec3(origin.x-drift.x,0.,origin.y-drift.y);
    vec3 stepUp=vec3(slope.x,1.,slope.y);
    p+=stepUp*(cloudBase()-p.y+.21*cloudDepth());
    float a=cloudShape(p,.21);
    float b=cloudShape(p+stepUp*(.25*cloudDepth()),.46);
    return smoothstep(-.04,.105,max(a,b));
}
vec3 skyReflection(vec3 ray) {
    vec3 sky=skyColor(ray);
    vec3 bank=mix(vec3(.10,.15,.23),vec3(.88,.9,.94),weather.x);
    bank*=1.-.31*weather.z-.37*climate.z;
    float cloud=cloudShade(worldPos,ray)*smoothstep(.01,.17,ray.y);
    return mix(sky,bank,.86*cloud);
}

// Each 50 m cell has 18 rows, 40 cm wide. Integrate the nearest row
// over the pixel footprint and fade it before the spacing aliases.
float fieldCoverage(float coord,float width) {
    float x=mod(coord+125.,50.)-1.;
    float nearest=clamp(round(x/2.7),0.,17.)*2.7;
    float overlap=clamp(.2+.5*width-abs(x-nearest),0.,min(width,.4));
    return overlap/max(width,.0001)*(1.-smoothstep(.65,1.35,width));
}

void main(){
    vec3 toEye=eye-worldPos;
    float dist=length(toEye);
    vec3 view=toEye/max(dist,.001);
    vec3 n=normalize(cross(dFdx(worldPos),dFdy(worldPos)));
    float day=weather.x,rain=weather.y,cover=weather.z;
    vec3 light=sun.y>0.?sun:moon;
    float lambert=max(0.,dot(n,light));
    float sky=.5+.5*n.y;
    float ao=occlusion(n);
    float warmth=1.-smoothstep(.06,.68,sun.y);
    float power=directLight.a;
    float irradiance=0.;
    if(lambert>0. && power>0.) {
        float cloud=cloudShade(worldPos,light);
        irradiance=power*lambert*(1.-shadow(n))*(1.-.67*cloud);
    }
    vec3 beam=directLight.rgb*directLight.rgb*irradiance;

    // Approximate linear RGB. Separate the cool skylight from light
    // bounced off the soil, so shadows keep colour and readable facets.
    vec3 pigment=albedo;
    float width=fwidth(rowCoord);
    if(surface==16 || surface==32) pigment*=1.-.08*fieldCoverage(rowCoord,width);
    if(surface==48) {
        // A dark joint and a worn steel lip per link. Fade subpixel detail.
        float link=fract(rowCoord);
        float joint=1.-smoothstep(.055,.105,min(link,1.-link));
        float lip=1.-smoothstep(.04,.1,abs(link-.19));
        pigment*=1.+(.52*lip-.58*joint)*(1.-smoothstep(.12,.48,width));
    }
    float grey=dot(pigment,vec3(.24,.66,.10));
    vec3 base=mix(pigment,vec3(grey),.18+.16*(1.-day)+.14*rain);
    base*=base;
    vec3 fill=mix(vec3(.32,.255,.18),vec3(.37,.54,.79),sky*sky);
    fill=mix(fill,vec3(.51,.57,.65)*(.40+.60*sky),cover);
    vec3 indirect=fill*ambient*ambient*(1.-.18*warmth*day)*(1.-.78*ao);
    vec3 color=base*(indirect+beam)*(1.-.15*ao);

    // Reflected skylight on grazing faces, with a broader, weaker lobe
    // on dry paint than on wet surfaces. Do not smooth the mesh normals.
    float fresnel=pow(1.-clamp(dot(n,view),0.,1.),4.);
    float wet=max(rain,climate.x)*smoothstep(.4,.96,n.y);
    float gloss=pow(max(0.,dot(n,normalize(view+light))),32.+wet*48.);
    color+=beam*gloss*(.022+.08*fresnel+.24*wet);
    vec3 reflection=reflect(-view,n);
    vec3 environment=skyColor(reflection);
    environment*=environment*smoothstep(-.35,.18,reflection.y)*(1.-ao);
    float sheen=(.012+.052*fresnel)*smoothstep(.02,.5,worldPos.y);
    if(surface==0) {
        // Only disturb the reflected sky. The waterline and its cast
        // shadows stay on the original plane, even through the optics.
        vec2 p=worldPos.xz+origin;
        vec2 q=mat2(.8,.6,-.6,.8)*p;
        vec2 wave=vec2(noise(q*vec2(2.4,1.6)+elapsed*.56),
                       noise(p*vec2(1.7,2.9)-elapsed*.43))-.5;
        float amplitude=.135*(1.-smoothstep(14.,74.,dist));
        vec3 ripple=normalize(n+vec3(wave.x,0.,wave.y)*amplitude);
        vec3 ray=reflect(-view,ripple);
        ray.y=abs(ray.y);
        vec3 skyLight=skyReflection(ray);
        float glint=pow(max(0.,dot(ray,light)),240.);
        environment=(skyLight*skyLight+beam*glint*12.)*(1.-ao);
        sheen=.10+.48*pow(1.-abs(dot(view,ripple)),5.);
    } else if(wet>0.) {
        color*=1.-.34*wet;
        sheen+=.20*wet*fresnel;
        if(climate.x>.02 && worldPos.y>=-.13 && worldPos.y<=.04 && n.y>.98 && dist<145.) {
            vec2 p=worldPos.xz+origin;
            // Roads hold more standing water than grass and soft earth.
            float depth=climate.x*mix(.73,1.,smoothstep(-.075,-.036,worldPos.y));
            float pool=poolMask(p,depth,dist);
            if(pool>0.) {
                vec2 wave=vec2(0.);
                if(rain>.0 && dist<26.)
                    wave=.16*rain*rings(p*2.4)*(1.-smoothstep(9.,26.,dist));
                vec3 ray=reflect(-view,normalize(vec3(wave.x,1.,wave.y)));
                ray.y=abs(ray.y);
                vec3 reflected=skyReflection(ray);
                vec3 glint=beam*pow(max(0.,dot(ray,light)),440.)*8.;
                environment=mix(environment,(reflected*reflected+glint)*(1.-ao),pool);
                color*=1.-.43*pool;
                sheen=mix(sheen,.15+.72*fresnel,pool);
            }
        }
    }
    color=mix(color,environment,sheen);
    color+=climate.w*vec3(.61,.76,1.)*(base+.054)*(.35+1.5*max(dot(n,bolt),0.))*(1.-ao);
    if(flare.w>0.) {
        vec3 delta=flare.xyz-worldPos;
        float falloff=flare.w/(1.+dot(delta,delta)*.00014);
        color+=base*vec3(1.6,.89,.34)*falloff*(.28+1.1*max(dot(n,normalize(delta)),0.));
    }
    for(int i=0;i<4;i++) {
        if(fires[i].w==0.) break;
        vec3 delta=fires[i].xyz-worldPos;
        float d2=dot(delta,delta);
        float falloff=fires[i].w*(1.-smoothstep(64.,400.,d2))/(1.+.085*d2);
        float facing=max(0.,dot(n,delta)*inversesqrt(max(d2,.001)));
        color+=(.055+base)*vec3(2.4,.64,.105)*falloff*(.18+facing);
    }
    if(burst.w>0.){
        vec3 delta=burst.xyz-worldPos;
        float flash=burst.w/(1.+dot(delta,delta)*.012);
        color+=(.25+base)*vec3(1.8,.72,.18)*flash*(.24+max(0.,dot(n,normalize(delta))));
    }

    // Roll highlights off gently, then return to the sky's display space.
    color=sqrt(max(color,vec3(0.)));
    vec3 excess=max(color-.76,vec3(0.));
    color=min(color,vec3(.76))+excess/(1.+4.*excess);
    float fog=smoothstep(groundFog.y,1.03,dist/groundFog.x);
    float haze=(1.-exp(-dist*.00125))*.54*day;
    float scatter=pow(max(0.,dot(-view,sun)),6.)*(1.-cover)*day;
    vec3 air=skyColor(vec3(-view.x,0.,-view.z))+vec3(.10,.065,.025)*scatter;
    air+=battleGlow(-view);
    // Mist clings to low ground and thins above the tree line.
    float mist=climate.y*exp(-max(0.,worldPos.y)*.14);
    haze=1.-(1.-haze)*exp(-mist*dist*groundFog.z);
    float transmission=max(unitContrast,(1.-fog*.97)*(1.-haze));
    color=mix(air,color,transmission);
    finalColor=vec4(color,1.);
}
