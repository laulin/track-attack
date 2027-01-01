uniform sampler2D texture0;
uniform vec2 sampleStep;
in vec2 fragTexCoord;
out vec4 finalColor;

void main() {
    // The RGB channels illuminate dust and scratches. Alpha isolates
    // incandescent colours and white flashes before averaging the pixels.
    vec4 sum = vec4(0.);
    for (int j=0; j<6; ++j) {
        for (int i=0; i<6; ++i) {
            vec2 p = vec2(i,j)-2.5;
            vec2 weight = 3.5-abs(p);
            vec3 c = texture(texture0, clamp(fragTexCoord+p*.58*sampleStep, .001, .999)).rgb;
            float peak = max(c.r, max(c.g, c.b));
            float flame = smoothstep(.72,.98,c.r)*smoothstep(.24,.56,c.r-c.b)*smoothstep(.13,.46,c.g);
            float flash = smoothstep(.89,1.,min(c.r,min(c.g,c.b)));
            sum += weight.x*weight.y * vec4(c*c*smoothstep(.36,.96,peak), max(flame,.32*flash));
        }
    }
    vec2 offset = (fragTexCoord-.5)*vec2(textureSize(texture0,0)) - windowRect.xy;
    finalColor = sum/144. * (1.-smoothstep(.98,1.02,lensRadiusAt(offset)));
}
