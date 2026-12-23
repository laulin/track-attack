in vec3 vertexPosition;
in vec4 vertexColor;
uniform mat4 matModel;
uniform vec3 treeWind; // horizontal velocity (m/s), time (s)

// Tree vertices share a phase across detail levels and shadow passes.
// The trunk is fixed at ground level and bends towards the crown.
vec3 windPosition() {
    vec3 p = vertexPosition;
    if (vertexColor.a > .24 && vertexColor.a < .76) {
        float phase = (vertexColor.a - .25) * 12.56637;
        float t = treeWind.z;
        float bend = .87 + .17*sin(2.4*t + phase) + .08*sin(4.1*t - phase);
        vec2 lateral = vec2(-treeWind.y, treeWind.x);
        vec2 tilt = .0075 * (bend*treeWind.xy + .12*sin(2.1*t + phase)*lateral);
        tilt *= clamp(p.y*.1, 0., 1.);
        p.xz += p.y * tilt;
        p.y -= .5 * p.y * dot(tilt, tilt);
    }
    return p;
}
