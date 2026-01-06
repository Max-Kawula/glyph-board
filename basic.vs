#version 330

in vec3 vertexPosition;
in vec2 vertexTexCoord;
in vec2 vertexTexCoord2;
in vec4 vertexColor;

// uniform mat4 mvp;
// uniform mat4 matProjection;
uniform mat4 matModel;
uniform mat4 matView;
uniform mat4 orthoMat;

out vec3 fragPosition;
out vec2 fragTexCoord;
out vec2 fragTexCoord2;
out vec4 fragColor;

void main(void)
{
    fragPosition = vec3(orthoMat*vec4(vertexPosition, 1.0));
    fragTexCoord = vertexTexCoord;
    fragTexCoord2 = vertexTexCoord2;
    fragColor = vertexColor;

    gl_Position = orthoMat*vec4(vertexPosition, 1.0);
}

//"vertexPosition"    // Bound by default to shader location: RL_DEFAULT_SHADER_ATTRIB_LOCATION_POSITION
//"vertexTexCoord"    // Bound by default to shader location: RL_DEFAULT_SHADER_ATTRIB_LOCATION_TEXCOORD
//"vertexNormal"      // Bound by default to shader location: RL_DEFAULT_SHADER_ATTRIB_LOCATION_NORMAL
//"vertexColor"       // Bound by default to shader location: RL_DEFAULT_SHADER_ATTRIB_LOCATION_COLOR
//"vertexTangent"     // Bound by default to shader location: RL_DEFAULT_SHADER_ATTRIB_LOCATION_TANGENT
//"vertexTexCoord2"   // Bound by default to shader location: RL_DEFAULT_SHADER_ATTRIB_LOCATION_TEXCOORD2
//"vertexBoneIds"     // Bound by default to shader location: RL_DEFAULT_SHADER_ATTRIB_LOCATION_BONEIDS
//"vertexBoneWeights" // Bound by default to shader location: RL_DEFAULT_SHADER_ATTRIB_LOCATION_BONEWEIGHTS
//"mvp"               // model-view-projection matrix
//"matView"           // view matrix
//"matProjection"     // projection matrix
//"matModel"          // model matrix
//"matNormal"         // normal matrix (transpose(inverse(matModelView)))
//"colDiffuse"        // color diffuse (base tint color, multiplied by texture color)
//S  "boneMatrices"   // bone matrices
//"texture0"          // texture0 (texture slot active 0)
//"texture1"          // texture1 (texture slot active 1)
//"texture2"          // texture2 (texture slot active 2)
