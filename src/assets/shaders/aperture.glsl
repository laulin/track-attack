uniform vec4 windowRect; // Offset from screen centre and half extents, in pixels.
uniform vec3 lensShape;  // Kind, binocular offset or bevel, start of the curved edge.

// Distance to the optical axis in units of the clear radius.
float lensRadiusAt(vec2 p) {
    vec2 q = abs(p);
    vec2 size = windowRect.zw;
    if (lensShape.x == 3.) {
        float corner = (q.x+q.y)/(size.x+size.y-lensShape.y);
        return max(corner, max(q.x/size.x, q.y/size.y));
    }
    if (lensShape.x == 1. || lensShape.x == 2.)
        return length(vec2(q.x-lensShape.y, q.y))/size.y;
    return 0.;
}
