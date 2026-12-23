uniform vec3 sun, moon, zenith, horizon, eye, weather;
uniform vec4 flare, horizonFlash;
uniform vec2 origin, drift;
uniform vec3 bolt;
// Soil water, ground mist, storm intensity, lightning pulse.
uniform vec4 climate;
uniform float elapsed;
out vec4 finalColor;

float hash(vec2 p) {
    vec3 q=fract(p.xyx*vec3(.1031,.1030,.0973));
    q+=dot(q,q.yzx+33.33);
    return fract((q.x+q.y)*q.z);
}
float noise(vec2 p) {
    vec2 i=floor(p),u=fract(p);
    u=u*u*(3.-2.*u);
    return mix(mix(hash(i),hash(i+vec2(1,0)),u.x),
               mix(hash(i+vec2(0,1)),hash(i+1.),u.x),u.y);
}

// Sample one moving cloud field along the view ray for the sky, and
// towards the light for the ground. The offset survives camera rebasing.
float clouds(vec3 point, vec3 ray) {
    vec2 p=(origin+point.xz+ray.xz*((515.-point.y)/(.12+max(0.,ray.y))))/210.;
    p-=drift/210.;
    mat2 bend=mat2(1.62,1.21,-1.21,1.62);
    float n=.54*noise(p);
    p=bend*p; n+=.265*noise(p);
    p=bend*p; n+=.13*noise(p);
    p=bend*p; n+=.065*noise(p);
    return n;
}
float cloudCover(float density) {
    return smoothstep(.49-.36*weather.z,.75-.21*weather.z,density);
}
vec3 skyColor(vec3 ray) {
    float warmth=(1.-smoothstep(.04,.53,sun.y))*smoothstep(-.23,.02,sun.y);
    vec3 clear=mix(horizon,zenith,1.-exp(-max(0.,ray.y)*4.2));
    float glow=climate.w*(.15+.45*pow(max(0.,dot(ray,bolt)),15.));
    clear+=vec3(.69,.78,1.)*glow;
    return clear+vec3(.40,.16,.042)*exp(-length(ray-sun)*2.)*warmth*(1.-weather.z);
}

// A sharp yellow front followed by a wider, slower copper glow. Also
// scatter it in the distance fog so the horizon doesn't cut it in half.
vec3 battleGlow(vec3 ray) {
    if(horizonFlash.w<=0.) return vec3(0.);
    vec2 d=ray.xz-horizonFlash.xy;
    float x2=dot(d,d);
    float h=max(0.,ray.y);
    float core=exp(-x2*1220.-h*h*5600.);
    float halo=exp(-x2*42.-h*h*140.);
    return vec3(1.,.61,.23)*core*horizonFlash.z*2.15
          +vec3(1.,.31,.074)*halo*horizonFlash.w*.71;
}
