// Short, increasingly spaced samples towards the sun or moon estimate
// optical depth inside the bank without a second full march.
float shadowDensity(vec3 p,float h) {
    if(h>=1. || h<=0.) return 0.;
    return clamp(5.*cloudShape(p,h),0.,1.);
}

void main() {
    vec3 ray=viewRay();
    finalColor=vec4(0.);
    if(ray.y<=.01) return;
    float base=cloudBase(),depth=cloudDepth();
    float start=(base-eye.y)/ray.y;
    float span=min(depth/ray.y,15500.-start);
    if(span<=0.) return;
    float day=weather.x,cover=weather.z,storm=climate.z;
    float twilight=smoothstep(-.14,.045,sun.y);
    float warm=1.-smoothstep(.03,.46,sun.y);
    vec3 light=sun.y>-.14?sun:moon;
    float facing=max(0.,dot(ray,light));
    float rim=pow(facing,14.)+.8*pow(facing,100.);
    vec3 lowSun=mix(vec3(1.,.56,.24),vec3(1.,.34,.14),smoothstep(-.75,.75,-sun.x));
    vec3 sunlight=mix(vec3(1.,.98,.93),lowSun,warm);
    vec3 beam=sunlight*twilight+vec3(.09,.15,.25)*smoothstep(.14,.23,-sun.y)*smoothstep(0.,.2,moon.y);
    beam*=(.57+.43*rim)*(1.-.84*cover);
    vec3 ambient=mix(vec3(.045,.078,.14),vec3(.49,.57,.67),day);
    ambient=mix(ambient,vec3(.48,.33,.40),warm*twilight*(1.-cover));
    ambient*=1.-.54*storm;
    vec3 haze=skyColor(ray);
    float extinction=.000076+.00015*weather.y+.00013*climate.y;
    float flash=climate.w*(.14+1.18*pow(max(0.,dot(ray,bolt)),24.));

    // Spend more samples at the base when the ceiling closes in.
    float bias=.78*smoothstep(.5,1.,cover);
    float stride=1./float(CLOUD_STEPS);
    // Spatial dithering breaks up slice boundaries without temporal noise.
    float jitter=fract(52.982*fract(dot(gl_FragCoord.xy,vec2(.06711056,.00583715))));
    vec3 origin3=eye+vec3(origin.x-drift.x,0.,origin.y-drift.y);
    vec3 sum=vec3(0.);
    float trans=1.;
    for(int i=0;i<CLOUD_STEPS;i++) {
        float u=(float(i)+.13+.74*jitter)*stride;
        float t=start+span*u*(1.-bias+bias*u);
        float ds=span*stride*(1.-bias+2.*bias*u);
        vec3 p=origin3+ray*t;
        float h=(p.y-base)/depth;
        float shape=cloudShape(p,h);
        if(shape<-.095) continue;
        vec2 detail=volume(p/528.+vec3(elapsed*.00064,-elapsed*.0018,.0));
        vec2 fringe=volume(p.zxy/173.+vec3(.0,elapsed*.0021,-elapsed*.0031));
        shape+=.047*(detail.r-.5)+.095*(detail.g-.47)+.051*(fringe.g-.47);
        float density=smoothstep(0.,.19,shape);
        if(density<=0.) continue;
        float dh=light.y/depth;
        float tau=.76*shadowDensity(p+light*54.,h+dh*54.)
                 +1.24*shadowDensity(p+light*152.,h+dh*152.)
                 +1.9*shadowDensity(p+light*340.,h+dh*340.);
        float scatter=exp(-tau)+.16*exp(-tau*.23);
        float fill=.80+.57*h-.29*density;
        fill+=cover*(.075-.11*tau*twilight+.41*h-.36*shape);
        vec3 color=ambient*max(.24,fill)+beam*scatter;
        color+=vec3(.67,.78,1.)*flash*(1.12-.54*density);
        float opacity=1.-exp(-density*ds*.016);
        float air=exp(-t*extinction);
        sum+=trans*opacity*mix(haze,color,air);
        trans*=1.-opacity;
        if(trans<.012) break;
    }
    // Integrate light through gaps below the cloud base near a low sun.
    // The projected shadows stay in world space even outside the view.
    float shafts=smoothstep(.04,.18,sun.y)*(1.-smoothstep(.26,.65,sun.y))
                *smoothstep(.68,.97,facing)*(1.-cover);
    if(shafts>.001) {
        float openSky=0.;
        vec3 toSun=sun/sun.y;
        for(int i=0;i<8;i++) {
            vec3 p=origin3+ray*min(start,4500.)*((float(i)+jitter)/8.);
            p+=toSun*(base+depth*.32-p.y);
            openSky+=1.-smoothstep(-.04,.10,cloudShape(p,.32));
        }
        sum+=sunlight*shafts*(openSky/8.)*.16*smoothstep(.025,.16,ray.y);
    }
    // Premultiplied colour preserves fine boundaries during upsampling.
    finalColor=vec4(sum,1.-trans)*(1.-smoothstep(8000.,15500.,start));
}
