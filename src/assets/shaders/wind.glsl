in vec3 vertexPosition;
in vec4 vertexColor;
in vec2 vertexTexCoord;
in vec3 vertexNormal; // local axle centre on vehicle meshes
uniform vec3 vehicleTravel; // forward metres, turn in radians, enabled

float wheelDistance() {
    return vehicleTravel.x - vertexNormal.x * vehicleTravel.y;
}

uniform mat4 matModel;
uniform vec3 treeWind; // horizontal velocity (m/s), time (s)

vec3 animatedPosition() {
    vec3 p = vertexPosition;
    if (vehicleTravel.z > 0. && vertexTexCoord.y > 0.) {
        // Forward is -Z. The bottom of the wheel moves aft relative to the hull.
        float angle = wheelDistance() / vertexTexCoord.y;
        float c = cos(angle), s = sin(angle);
        p.yz = vertexNormal.yz + mat2(c,-s,s,c) * (p.yz - vertexNormal.yz);
    }
    // Tree vertices share a phase across detail levels and shadow passes.
    // The trunk is fixed at ground level and bends towards the crown.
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
