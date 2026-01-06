#version 330

in vec3 fragPosition;
in vec2 fragTexCoord;
in vec2 fragTexCoord2;
in vec4 fragColor;

uniform sampler2D texture0;
uniform sampler2D texture2;

out vec4 finalColor;

void main(void)
{
    vec4 texelColor = texture(texture0, fragTexCoord);

    finalColor = texelColor * fragColor;
    //finalColor = vec4(color, 1.0);
}
