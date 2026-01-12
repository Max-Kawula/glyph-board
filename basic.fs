#version 330

in vec3 fragPosition;
in vec2 fragTexCoord;
in vec4 fragColor;
in vec4 bragColor;

uniform sampler2D texture0;
uniform sampler2D texture2;

out vec4 finalColor;

void main(void)
{
    vec4 textMask = texture(texture0, fragTexCoord);
    finalColor = mix(bragColor, fragColor, textMask.r);
}
