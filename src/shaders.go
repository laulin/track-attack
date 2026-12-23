package main

import rl "github.com/gen2brain/raylib-go/raylib"

func loadShader(vertex, fragment string) rl.Shader {
	header := "#version 330\n"
	switch rl.GetVersion() {
	case rl.OpenglEs20, rl.OpenglEs30:
		// The bundled Linux ARM64 raylib uses the ES 2 backend. Our shaders
		// need an ES 3 capable driver for texelFetch and textureSize.
		header = "#version 300 es\nprecision highp float;\nprecision highp int;\nprecision highp sampler2D;\n"
		if vertex == "" {
			// Raylib's default ES 2 vertex shader cannot link with ES 3 fragments.
			vertex = screenVertex
		}
	}
	if vertex != "" {
		vertex = header + vertex
	}
	return rl.LoadShaderFromMemory(vertex, header+fragment)
}

const screenVertex = `
in vec3 vertexPosition;
in vec2 vertexTexCoord;
in vec4 vertexColor;
uniform mat4 mvp;
out vec2 fragTexCoord;
out vec4 fragColor;
void main() {
    fragTexCoord = vertexTexCoord;
    fragColor = vertexColor;
    gl_Position = mvp * vec4(vertexPosition, 1.0);
}`
