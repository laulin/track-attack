uniform sampler2D texture0;
uniform vec2 lens; // Radius in pixels and start of the curved edge.
in vec2 fragTexCoord;
out vec4 finalColor;

vec3 sceneColor() {
    if (lens.x <= 0.) return texture(texture0, fragTexCoord).rgb;
    vec2 ray = fragTexCoord - vec2(.5);
    float r = length(ray * vec2(textureSize(texture0, 0))) / lens.x;
    if (r <= lens.y || r > 1.) return texture(texture0, fragTexCoord).rgb;
    // Barrel distortion grows quadratically outside the calibrated field.
    // The red and blue rays diverge by about one pixel each at 720p.
    float edge = r - lens.y;
    vec2 bend = ray * (edge * edge / r);
    vec2 uv = fragTexCoord + bend;
    vec2 fringe = .09 * bend;
    return vec3(texture(texture0, uv + fringe).r,
                texture(texture0, uv).g,
                texture(texture0, uv - fringe).b);
}

void main() {
    finalColor = vec4(grade(sceneColor(), fragTexCoord), 1.);
}
