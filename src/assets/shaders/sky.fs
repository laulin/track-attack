uniform vec3 screen, viewDir;
uniform vec4 tracers[16];
uniform float tracerCount;

// Measure the distance to the luminous part of the trajectory in angular
// units. Keep a minimum pixel width in the wide view and a fine core at zoom.
vec3 tracerLight(vec3 ray) {
    vec3 light=vec3(0.);
    float width=max(.00049,.86/screen.z);
    for(int i=0;i<int(tracerCount);i++) {
        vec4 head=tracers[2*i];
        vec3 delta=tracers[2*i+1].xyz-head.xyz;
        vec3 p=ray-head.xyz;
        float age=clamp(dot(p,delta)/max(dot(delta,delta),1e-10),0.,1.);
        vec3 offset=p-delta*age;
        float r2=dot(offset,offset)/(width*width);
        float energy=head.w*(1.-age*age);
        light+=energy*(vec3(1.,.50,.16)*exp(-r2*1.6)
                     +vec3(.50,.065,.012)*exp(-r2*.086));
    }
    return light;
}

float stars(vec2 p) {
    vec2 cell=floor(p);
    float v=hash(cell);
    vec2 q=fract(p)-.2-.60*vec2(hash(cell+7.),hash(cell-2.));
    float size=.028+.056*hash(cell+11.);
    return smoothstep(.92,1.,v)*(1.-smoothstep(.0,size,length(q)));
}
// A fixed, irregular path between the illuminated cloud and the horizon.
// Both strokes of a discharge follow the same channel.
float lightning(vec3 ray) {
    if(climate.w<.001 || dot(ray,bolt)<.88 || ray.y<0.) return 0.;
    float y=ray.y;
    vec2 p=vec2(y,bolt.x+bolt.z);
    float path=.096*(y-.27)+.052*(noise(p*26.)-.5)
              +.021*(noise(p*72.)-.5)+.009*(noise(p*231.)-.5);
    float x=dot(ray.xz,vec2(bolt.z,-bolt.x))/length(bolt.xz)-path;
    float branch=abs(x-.39*(.174-y)-.012*(noise(p*101.)-.5));
    float glow=2.7*exp(-abs(x)*540.)+.65*exp(-abs(x)*73.);
    glow+=.8*exp(-branch*680.)*smoothstep(.056,.146,y)*(1.-smoothstep(.17,.18,y));
    return climate.w*glow*(1.-smoothstep(.18,.31,y))*smoothstep(.0,.034,y);
}

void main() {
    vec3 right=normalize(cross(viewDir,vec3(0,1,0)));
    vec3 up=cross(right,viewDir);
    vec2 uv=(gl_FragCoord.xy-.5*screen.xy)/screen.z;
    vec3 ray=normalize(viewDir+uv.x*right+uv.y*up);
    float y=max(0.,ray.y),day=weather.x,cover=weather.z;
    float skyFade=smoothstep(.0,.08,y);
    vec3 sky=skyColor(ray);
    float sunDist=length(ray-sun);
    float warmth=(1.-smoothstep(.04,.53,sun.y))*smoothstep(-.23,.02,sun.y);
    if(day<1.) {
        vec2 st=ray.xz/(1.+y)*82.;
        sky+=vec3(.85,.91,1.)*stars(st)*skyFade*(1.-day);
        vec3 delta=ray-moon;
        float d=length(delta);
        float lunar=(1.-day)*smoothstep(-.02,.04,moon.y);
        sky+=vec3(.45,.65,1.)*lunar*(.33*exp(-d*9.)+.52*exp(-d*49.));
        float craters=noise(delta.xy*153.)*.15+noise(delta.xy*56.)*.22;
        sky=mix(sky,vec3(.94,.97,1.)-craters,lunar*(1.-smoothstep(.022,.024,d)));
    }
    float shine=smoothstep(-.04,.04,sun.y)*(1.-cover);
    sky+=vec3(1.,.72,.35)*shine*(.4*exp(-sunDist*8.)+.7*exp(-sunDist*42.));
    sky=mix(sky,vec3(1.,.97,.78),shine*(1.-smoothstep(.022,.025,sunDist)));

    float n=clouds(eye,ray);
    float cloud=cloudCover(n)*skyFade;
    vec3 silver=mix(vec3(.115,.17,.265),vec3(.98,.95,.89),day);
    silver=mix(silver,vec3(.48,.53,.58)*(.29+.71*day),cover);
    silver+=vec3(.38,.17,.04)*warmth*exp(-sunDist*2.);
    silver*=1.-climate.z*(.26+.26*n);
    silver+=vec3(.66,.77,1.)*climate.w*(.14+.59*pow(max(0.,dot(ray,bolt)),19.));
    sky=mix(sky,silver*(1.53-.95*n),cloud*(.89+.10*cover));
    sky=mix(sky,horizon,climate.y*exp(-y*4.));
    sky+=vec3(.78,.88,1.)*lightning(ray);

    if(flare.w>0.) {
        vec3 f=normalize(flare.xyz-eye);
        float d=length(ray-f);
        float tail=length(vec2(length(ray.xz-f.xz),max(0.,f.y-ray.y)));
        float smoke=exp(-tail*80.-abs(ray.y-f.y)*14.);
        sky+=flare.w*vec3(1.,.73,.40)*(.33*exp(-d*7.)+1.6*exp(-d*69.)+2.*exp(-d*300.)+.15*smoke);
    }
    sky+=battleGlow(ray)*(.8+.34*n+.78*cloud);
    if(tracerCount>0.) sky+=tracerLight(ray);
    finalColor=vec4(sky,1.);
}
