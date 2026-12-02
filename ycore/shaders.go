package ycore

const (
	genVertex = `
#version 430
layout(location = 0) in vec3 pos;
layout(location = 1) in vec3 norm;
layout(location = 2) in vec2 tc;
layout(location = 3) in vec2 tc2;
layout(location = 4) in vec4 color;
layout(location = 5) in vec4 tangent;
layout(location = 6) in uvec4 joints;
layout(location = 7) in vec4 weights;

layout(location = 10) in uint dInx;
layout(location = 11) in uint primInx;

struct per_object_transform {
	mat4 world;
	mat4 normal;
};

layout(std430, binding = 0) buffer matrix_ssbo {
    per_object_transform world[];
};

layout(std430, binding = 1) buffer joint_ssbo {
	mat4 joints_mat[];
};

struct per_object_render_state {
	float alpha;
	uint render_flag;
	uint tex1;
	uint tex2;
	uint tex3;
	uint tex4;
	uint base_joint_idx;
	uint base_pbr_mat_idx;
};

layout(std430, binding = 2) buffer per_object_render_state_buffer {
	per_object_render_state data[];
}ors;

layout(std140, binding = 4) uniform vp {
	mat4 view_proj;
};

struct light {
	vec4 pos;
	vec4 color;
	float constant;
	float linear;
	float exponential;
	uint flag;
};

layout(std430,binding = 4) buffer render_parameters {
	vec3 view_pos;
	float game_time;
	mat4 shadow_matrix;
	light l[128];
}render_params;

out data {
	vec3 pos;
	vec3 normal;
	vec2 tc;
	vec4 color;
	vec4 light_space_position;
	flat uint prim_index;
	flat uint draw_index;
}vs_out;


mat4 animatedMat() {
	mat4 skin_mat = weights.x * joints_mat[ors.data[dInx].base_joint_idx+int(joints.x)] +
		weights.y * joints_mat[ors.data[dInx].base_joint_idx+int(joints.y)] +
		weights.z * joints_mat[ors.data[dInx].base_joint_idx+int(joints.z)] +
		weights.w * joints_mat[ors.data[dInx].base_joint_idx+int(joints.w)];
	return skin_mat;
}
void main() {
	if((ors.data[dInx].render_flag & (1 << 5)) != 0) {
		mat4 skin_mat = animatedMat();
		vs_out.pos = vec3(world[dInx].world * skin_mat * vec4(pos, 1.0));
		mat4 skin_mat_normal = transpose(inverse(skin_mat));
		vs_out.normal = mat3(world[dInx].normal * skin_mat_normal) * norm;
	}else {
		vs_out.pos = vec3(world[dInx].world * vec4(pos, 1.0));
		vs_out.normal = mat3(world[dInx].normal) * norm;
	}
	vs_out.tc = tc;
	vs_out.draw_index = dInx;
	vs_out.prim_index = primInx;
	vs_out.light_space_position = render_params.shadow_matrix * vec4(vs_out.pos, 1.0);
	gl_Position = view_proj * vec4(vs_out.pos, 1.0);
};

	`
	blingPhongFragment = `
#version 430
layout(location = 0) out vec4 out_color;
in data {
	vec3 pos;
	vec3 normal;
	vec2 tc;
	vec4 color;
	vec4 light_space_position;
	flat uint prim_index;
	flat uint draw_index;
}fs_in;

struct light {
	vec4 pos;
	vec4 color;
	float constant;
	float linear;
	float exponential;
	uint flag;
};

struct pbr_material_data {
	vec4 base_color_factor;
	float metallic_factor;
	float roughness_factor;
	vec3 emissive_factor;
};

struct per_object_render_state {
	float alpha;
	uint render_flag;
	uint tex1;
	uint tex2;
	uint tex3;
	uint tex4;
	uint base_joint_idx;
	uint base_pbr_mat_idx;
};

layout(std430, binding = 2) buffer per_object_render_state_buffer {
	per_object_render_state data[];
}ors;

layout(std140, binding= 2) uniform material_s {
    vec4 diffuse;
    vec4 ambient;
    vec4 specular;
    vec4 emissive_shineness;
} material;

layout(std430,binding = 4) buffer render_parameters {
	vec3 view_pos;
	float game_time;
	mat4 shadow_matrix;
	light l[128];
}render_params;

layout(std430, binding = 5) buffer pbr_material_data_buffer {
	pbr_material_data data[];
}pbr_data;

layout(location = 5) uniform sampler2D textures[14]; //only 14 slots
layout(binding = 15) uniform sampler2DShadow shadow_map;

float shadow_factor(vec4 light_pos, float bias) {
	vec3 p = light_pos.xyz / light_pos.w;
	p = p * 0.5 + 0.5;
	if (p.z > 1.0) return 0.0;

	vec2 texel = 1.0 / vec2(textureSize(shadow_map, 0));
	float lit = 0.0;
	for (int x = -1; x <= 1; ++x)
		for (int y = -1; y <= 1; ++y)
			lit += texture(shadow_map, vec3(p.xy + vec2(x, y) * texel, p.z - bias));
	return 1.0 - lit / 9.0;
}

//factor this so it works for point light and directional lights
vec4 calculate_bling_phong(int light_index, vec4 color) {
	vec3 light_direction;
	light l = render_params.l[light_index];
	if((l.flag&(1 << 0)) != 0){
		light_direction = normalize(vec3(l.pos) - fs_in.pos);
	}
	else if((l.flag&(1 << 1)) != 0) {
		light_direction = normalize(vec3(-l.pos));
	}
	vec3 view_direction = normalize(render_params.view_pos - fs_in.pos);
	vec3 halfway_direction = normalize(light_direction + view_direction);
	vec3 normal = normalize(fs_in.normal);
	float ndl = dot(normal, light_direction);
	float bias = mix(0.00025, 0.0, ndl);  
	float shadow = shadow_factor(fs_in.light_space_position, bias);

	float specular_factor = pow(max(dot(normal, halfway_direction), 0.0), 64.0);
	vec4 specular = render_params.l[light_index].color * specular_factor;

	float diffuse_factor = max(dot(normal, light_direction), 0.0);
	vec4 diffuse = render_params.l[light_index].color * diffuse_factor;
	vec4 ambient = render_params.l[light_index].color * 0.025;

	vec4 lighting = ((1.0 - shadow) * (ambient + diffuse + specular)) * color; 
	return lighting;
}

void main() {
	if((ors.data[fs_in.draw_index].render_flag & (1 << 1)) != 0) {
		vec4 color = texture(textures[ors.data[fs_in.draw_index].tex1], fs_in.tc);
		out_color = vec4(calculate_bling_phong(0, color).xyz, ors.data[fs_in.draw_index].alpha);
		return;
	} else if((ors.data[fs_in.draw_index].render_flag & (1 << 5)) != 0){
	 	vec4 color = vec4(0.5); //pbr_data.data[ors.data[fs_in.draw_index].base_pbr_mat_idx + fs_in.prim_index].base_color_factor;
		out_color = vec4(calculate_bling_phong(0, color).xyz, ors.data[fs_in.draw_index].alpha);
	}else {
		out_color =  vec4(calculate_bling_phong(0, vec4(1.0)).xyz, ors.data[fs_in.draw_index].alpha);
	}
}	
	`

	shadowVertexShader = `
#version 430
layout(location = 0) in vec3 pos;
layout(location = 6) in uvec4 joints;
layout(location = 7) in vec4 weights;
layout(location = 10) in uint dInx;
struct per_object_transform {
	mat4 world;
	mat4 normal;
};

layout(std430, binding = 0) buffer matrix_ssbo {
    per_object_transform world[];
};

layout(std430, binding = 1) buffer joint_ssbo {
	mat4 joints_mat[];
};

struct per_object_render_state {
	float alpha;
	uint render_flag;
	uint tex1;
	uint tex2;
	uint tex3;
	uint tex4;
	uint base_joint_idx;
	uint base_pbr_mat_idx;
};

layout(std430, binding = 2) buffer per_object_render_state_buffer {
	per_object_render_state data[];
}ors;

layout(std140, binding = 4) uniform vp {
	mat4 viewproj;
};

mat4 animatedMat() {
	mat4 skin_mat = weights.x * joints_mat[ors.data[dInx].base_joint_idx+int(joints.x)] +
		weights.y * joints_mat[ors.data[dInx].base_joint_idx+int(joints.y)] +
		weights.z * joints_mat[ors.data[dInx].base_joint_idx+int(joints.z)] +
		weights.w * joints_mat[ors.data[dInx].base_joint_idx+int(joints.w)];
	return skin_mat;
}

void main() {
	vec4 vpos;
	if((ors.data[dInx].render_flag & (1 << 5)) != 0) {
		mat4 skin_mat = animatedMat();
		vpos = world[dInx].world * skin_mat * vec4(pos, 1.0);
	}else {
		vpos = world[dInx].world * vec4(pos, 1.0);
	}
	gl_Position = viewproj * vpos;
};
	`
	shadowFragmentShader = `
#version 430

void main() {
	//
}
	`
	gbufferVertex = `
#version 430 core
layout(location = 0) in vec3 pos;
layout(location = 1) in vec3 norm;
layout(location = 2) in vec2 tc;
layout(location = 3) in vec4 color;
layout(location = 10) in uint dInx;

struct per_object_transform {
	mat4 world;
	mat4 normal;
};

layout(std430, binding = 0) buffer matrix_ssbo {
    per_object_transform world[];
};
layout(std140, binding = 4) uniform vp {
	mat4 view_proj;
};
out data {
	vec4 pos;
	vec3 normal;
	vec2 tc;
	vec4 color;
	flat uint draw_index;
}vs_out;

void main() {
    vs_out.tc     = tc;
    vs_out.pos    = world[dInx].world * vec4(pos, 1.0);
    vs_out.normal = mat3(world[dInx].normal) * norm; 
    vs_out.color  = color;
	gl_Position = viewproj * world[dInx].world * vec4(pos, 1.0);
}
	`

	gbufferFragment = `
#version 430 core

layout (location = 0) out vec4 positions;
layout (location = 1) out vec4 normals;
layout (location = 2) out vec4 albedo;
in data {
	vec4 pos;
	vec3 normal;
	vec2 tc;
	vec4 color;
	flat uint draw_index;
}fs_in;

layout(binding = 0) uniform sampler2D mdiffuse;

void main() {
    albedo = fs_in.color;
    positions = fs_in.pos;
    normals = vec4(fs_in.normal, 0.0);
}
	`
	screenquadVertex = `
	#version 430 core

const vec3 vertices[6] = vec3[6](
    vec3(-1.0, -1.0, 0.5),
    vec3(1.0, -1.0, 0.5),
    vec3(1.0,1.0,0.5),

    vec3(-1.0, -1.0,0.5),
    vec3(1.0,1.0,0.5),
    vec3(-1.0, 1.0, 0.5)
);

out vec2 fragUv;

void main() {
    vec4 pos = vec4(vertices[gl_VertexID], 1.0);
    gl_Position = pos;
    fragUv = vec2((pos.x * 0.5) + 0.5, (pos.y * 0.5) + 0.5);
}
	`
	screenquadShadowFrag = `
#version 430 core
out vec4 color;
in vec2 fragUv;

layout(binding = 0) uniform sampler2D tex;

void main() {
	//float r = texture(tex, fragUv).r;
	color = texture(tex, fragUv);
}
`

	gridVertexShader = `
#version 430
const vec3 positions[4] = vec3[4](
	vec3(-1.0, 0.0, -1.0),
	vec3(1.0, 0.0, -1.0),
	vec3(1.0, 0.0,  1.0),
	vec3(-1.0, 0.0, 1.0));
	
const int indices[6] = int[6](0, 2, 1,  0, 3, 2);
layout(std140, binding = 4) uniform vp {
	mat4 viewproj;
};
struct light {
	vec4 pos;
	vec4 color;
	float radius;
	float inner_radius;
	uint flag;
};
layout(std430,binding = 4) buffer render_parameters {
	vec3 view_pos;
	float game_time;
	mat4 shadow_matrix;
	light l[20];
}render_params;

out data{
	vec3 pos;
	vec4 light_space_position;
	flat vec2 campos;
}vs_out;
uniform float grid_size = 100.0;
layout(location = 2) uniform vec3 view_pos;
void main() {
	int index = indices[gl_VertexID];
	vec3 pos = positions[index] * grid_size;
	pos.x += view_pos.x;
	pos.z += view_pos.z;
	vs_out.campos = view_pos.xz;
	vs_out.pos = pos;
	vs_out.light_space_position = render_params.shadow_matrix * vec4(vs_out.pos, 1.0);
	gl_Position = viewproj * vec4(pos, 1.0);
}	
`
	gridFragmentShader = `
#version 430
layout(location = 0) out vec4 out_color;
in data {
	vec3 pos;
	vec4 light_space_position;
	flat vec2 campos;
}fs_in;

struct light {
	vec4 pos;
	vec4 color;
	float radius;
	float inner_radius;
	uint flag;
};
layout(std430,binding = 4) buffer render_parameters {
	vec3 view_pos;
	float game_time;
	mat4 shadow_matrix;
	light l[20];
}render_params;

uniform float min_pixels_between_cells = 2.0;
uniform float cell_size = 0.025;
uniform vec4  color_thin = vec4(0.5,0.5,0.5,1.0);
uniform vec4  color_thick = vec4(0.0, 0.0,0.0,1.0);
uniform sampler2D shadow_map;

float shadow_factor(vec4 light_pos) {
	vec3 proj_coords = light_pos.xyz / light_pos.w;
	proj_coords = proj_coords * 0.5 + 0.5;
	
	float closest_depth = texture(shadow_map, proj_coords.xy).r;
	float current_depth = proj_coords.z;
	float shadow = (current_depth > closest_depth ? 1.0 : 0.0);
	return shadow;
}

float log10(float x) {
	return log(x)/log(10);
}

vec2 calcAlpha(vec2 position, float grid_size_lod, vec2 dudv) {
	vec2 a = mod(position, grid_size_lod)/ (dudv);
	vec2 b = clamp(a, 0.0, 1.0);
	vec2 c = abs(b * 2 - vec2(1.0));
	vec2 d = vec2(1.0) - c;
	return d;
}
uniform float grid_size = 100.0;
void main() {
	vec2 dvx = vec2(dFdx(fs_in.pos.x), dFdy(fs_in.pos.x));
	vec2 dvy = vec2(dFdx(fs_in.pos.z), dFdy(fs_in.pos.z));
	float lx = length(dvx);
	float ly = length(dvy);
	vec2 dudv = vec2(lx, ly);
	float l = length(dudv);
	float LOD = max(0.0, log10(l * min_pixels_between_cells / cell_size) + 1);
	float grid_size_lod0 = cell_size * pow(10, floor(LOD));
	float grid_size_lod1 = grid_size_lod0 * 10.0;
	float grid_size_lod2 = grid_size_lod1 * 10.0;
	dudv *= 4.0;

	vec2 d = calcAlpha(fs_in.pos.xz, grid_size_lod0, dudv);
	float lod0a = max(d.x, d.y);

	d = calcAlpha(fs_in.pos.xz, grid_size_lod1, dudv);
	float lod1a = max(d.x, d.y);

	d = calcAlpha(fs_in.pos.xz, grid_size_lod2, dudv);
	float lod2a = max(d.x, d.y);
	float lod_fade = fract(LOD);
	vec4 color;
	if(lod2a > 0.0) {
		color = color_thick;
		color.a *= lod2a;
	}else{
		if(lod1a > 0.0) {
			color = mix(color_thick, color_thin, lod_fade);
			color.a *= lod1a;
		}else{
			color = color_thin;
			color.a *= (lod0a * 1.0 - lod_fade);
		}
	}
	float wl = length(fs_in.pos.xz - fs_in.campos) / grid_size;
	float opacity_falloff = 1.0 - clamp(wl, 0.0, 1.0);
	color.a *= opacity_falloff;
	float shadow = shadow_factor(fs_in.light_space_position);
	out_color = color; //* (1.0 - shadow);

}
`

	boundingBoxVert = `
#version 430
const vec3 positions[8] = vec3[8](
	vec3(-1.0, -1.0, -1.0),
	vec3(-1.0, 1.0, -1.0),
	vec3(1.0, -1.0,  -1.0),
	vec3(1.0, 1.0,  -1.0),
	vec3(1.0, -1.0,  1.0),
	vec3(1.0, 1.0,  1.0),
	vec3(-1.0, -1.0,  1.0),
	vec3(-1.0, 1.0, 1.0));
	
const int indices[36] = int[36](0, 1, 2,
		2, 1, 3,
		2, 3, 4,
		4, 3, 5,
		4, 5, 6,
		6, 5, 7,
		6, 7, 0,
		0, 7, 1,
		6, 0, 2,
		2, 4, 6,
		7, 5, 3,
		7, 3, 1);

layout(std140, binding = 4) uniform vp {
	mat4 view_proj;
};

layout(std430, binding = 0) buffer matrix_ssbo {
    mat4 world[];
};

void main() {
	vec3 position = positions[indices[gl_VertexID]];
	gl_Position = view_proj * world[gl_InstanceID] * vec4(position, 1.0);
}

`

	boundingBoxFrag = `
#version 430
layout(location = 0) out vec4 out_color;
layout(location = 0) uniform vec4 box_color;

void main() {
	out_color = box_color;
}
`

	linevert = `
#version 430
layout(location = 0) in vec3 pos;
layout(location = 1) in vec3 norm;
layout(location = 2) in vec2 tc;
layout(location = 3) in vec4 color;
layout(std140, binding = 4) uniform vp {
	mat4 view_proj;
};
out data {
	vec4 color;
}vs_out;

void main() {
	vs_out.color = color;
	gl_Position = view_proj * vec4(pos, 1.0);
}
`
	linefrag = `
#version 430
layout(location =0) out vec4 out_color;
in data {
	vec4 color;
}fs_in;

void main() {
	out_color = fs_in.color; //vec4(1.0, 0.0,0.0,1.0);
}
`
	pickVert = `
#version 430 core
layout(location = 0) in vec3 pos;
layout(location = 6) in uvec4 joints;
layout(location = 7) in vec4 weights;
layout(location = 10) in uint dInx;

layout(std140, binding = 4) uniform vp {
	mat4 view_proj;
};
struct per_object_transform {
	mat4 world;
	mat4 normal;
};

layout(std430, binding = 0) buffer matrix_ssbo {
    per_object_transform world[];
};
layout(std430, binding = 1) buffer joint_ssbo {
	mat4 joints_mat[];
};

struct per_object_render_state {
	float alpha;
	uint render_flag;
	uint tex1;
	uint tex2;
	uint tex3;
	uint tex4;
	uint base_joint_idx;
	uint base_pbr_mat_idx;
};

layout(std430, binding = 2) buffer per_object_render_state_buffer {
	per_object_render_state data[];
}ors;

vec4 animatedPosition(vec3 pos) {
	mat4 skinMat = weights.x * joints_mat[ors.data[dInx].base_joint_idx+int(joints.x)] +
		weights.y * joints_mat[ors.data[dInx].base_joint_idx+int(joints.y)] +
		weights.z * joints_mat[ors.data[dInx].base_joint_idx+int(joints.z)] +
		weights.w * joints_mat[ors.data[dInx].base_joint_idx+int(joints.w)];
	return skinMat * vec4(pos, 1.0);
}

flat out uint draw_index;
void main() {
	draw_index = dInx;
	vec4 outpos;
	if((ors.data[dInx].render_flag & (1 << 5)) != 0) {
		outpos = world[dInx].world * animatedPosition(pos);
	}else {
		outpos = world[dInx].world * vec4(pos, 1.0);
	}
	gl_Position =  view_proj * outpos;
}
`
	pickFrag = `
#version 430 core
layout(location = 0) out uvec4 frag_color;
flat in uint draw_index;
layout(std430, binding= 3) buffer object_index {
	uint tag[];
};

void main() {
	frag_color = uvec4(tag[draw_index], draw_index, gl_PrimitiveID, 1);
}

`
	ImguiVS = `#version 150
uniform mat4 ProjMtx;
in vec2 Position; in vec2 UV; in vec4 Color;
out vec2 Frag_UV; out vec4 Frag_Color;
void main() { Frag_UV = UV; Frag_Color = Color; gl_Position = ProjMtx * vec4(Position, 0, 1); }` + "\x00"
	ImguiFS = `#version 150
uniform sampler2D Texture;
in vec2 Frag_UV; in vec4 Frag_Color;
out vec4 Out_Color;
void main() { Out_Color = Frag_Color * texture(Texture, Frag_UV.st); }` + "\x00"
)
