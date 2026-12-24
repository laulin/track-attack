uniform vec3 screen, viewDir;
vec3 viewRay() {
    vec3 right=normalize(cross(viewDir,vec3(0,1,0)));
    vec3 up=cross(right,viewDir);
    vec2 uv=(gl_FragCoord.xy-.5*screen.xy)/screen.z;
    return normalize(viewDir+uv.x*right+uv.y*up);
}
