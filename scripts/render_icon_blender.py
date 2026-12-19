"""Headless Blender 3.4+ script to render the krnr v2.0.0 3D machined icon (1024x1024 RGBA PNG)."""
import math
import os
import sys
import bpy

out_path = sys.argv[-1] if len(sys.argv) > 1 and sys.argv[-1].endswith(".png") else "assets/logo/logo.png"

# Reset scene
bpy.ops.wm.read_factory_settings(use_empty=True)
scene = bpy.context.scene

# Render engine: Cycles CPU with denoising if available, else crisp Cycles 64 samples
scene.render.engine = "CYCLES"
scene.cycles.device = "CPU"
scene.cycles.samples = 96
scene.cycles.use_denoising = False
scene.cycles.use_adaptive_sampling = True
scene.cycles.adaptive_threshold = 0.02
scene.cycles.max_bounces = 6
scene.cycles.diffuse_bounces = 2
scene.cycles.glossy_bounces = 4
scene.render.resolution_x = 1024
scene.render.resolution_y = 1024
scene.render.resolution_percentage = 100
scene.render.film_transparent = True
scene.render.image_settings.file_format = "PNG"
scene.render.image_settings.color_mode = "RGBA"
scene.view_settings.view_transform = "Filmic"
scene.view_settings.look = "Medium High Contrast"
scene.view_settings.exposure = 0.25


def make_material(name, base_color, metallic=0.0, roughness=0.35, emission=None, emission_strength=0.0, clearcoat=0.0):
    mat = bpy.data.materials.new(name=name)
    mat.use_nodes = True
    nt = mat.node_tree
    bsdf = nt.nodes.get("Principled BSDF")
    bsdf.inputs["Base Color"].default_value = (*base_color, 1.0)
    bsdf.inputs["Metallic"].default_value = metallic
    bsdf.inputs["Roughness"].default_value = roughness
    if "Clearcoat" in bsdf.inputs:
        bsdf.inputs["Clearcoat"].default_value = clearcoat
    elif "Coat Weight" in bsdf.inputs:
        bsdf.inputs["Coat Weight"].default_value = clearcoat
    if emission is not None:
        em_key = "Emission Color" if "Emission Color" in bsdf.inputs else "Emission"
        bsdf.inputs[em_key].default_value = (*emission, 1.0)
        bsdf.inputs["Emission Strength"].default_value = emission_strength
    return mat


# Materials: Brushed Carbon Titanium, Dark Anodized Cavity, Machined Steel Rim, Luminous Amber Accent
mat_carbon = make_material("CarbonBody", (0.045, 0.055, 0.075), metallic=0.82, roughness=0.28, clearcoat=0.35)
mat_cavity = make_material("GraphiteCavity", (0.014, 0.018, 0.026), metallic=0.35, roughness=0.42)
mat_rim = make_material("MachinedSteel", (0.38, 0.43, 0.52), metallic=0.95, roughness=0.18)
mat_amber = make_material(
    "AmberCore",
    (0.96, 0.62, 0.04),
    metallic=0.35,
    roughness=0.14,
    emission=(1.0, 0.58, 0.04),
    emission_strength=2.6,
    clearcoat=0.6,
)
mat_amber_metal = make_material(
    "AmberBrass",
    (0.92, 0.56, 0.06),
    metallic=0.92,
    roughness=0.16,
    emission=(0.95, 0.52, 0.02),
    emission_strength=0.55,
)


def add_beveled_box(name, size, loc, rot=(0, 0, 0), bevel_w=0.12, bevel_seg=6, mat=None):
    bpy.ops.mesh.primitive_cube_add(size=1.0, location=loc, rotation=rot)
    obj = bpy.context.active_object
    obj.name = name
    obj.scale = size
    bpy.ops.object.transform_apply(location=False, rotation=False, scale=True)
    bev = obj.modifiers.new(name="Bevel", type="BEVEL")
    bev.width = bevel_w
    bev.segments = bevel_seg
    bev.limit_method = "NONE"
    bpy.ops.object.shade_smooth()
    if mat:
        obj.data.materials.append(mat)
    return obj


# 1. Outer Machined Carbon Squircle Chassis
chassis = add_beveled_box("Chassis", (3.6, 3.6, 0.72), (0, 0, 0), bevel_w=0.62, bevel_seg=10, mat=mat_carbon)

# 2. Machined Metallic Bezel Frame (slightly proud around recessed cavity)
bezel = add_beveled_box("Bezel", (3.12, 3.12, 0.16), (0, 0, 0.34), bevel_w=0.48, bevel_seg=8, mat=mat_rim)

# 3. Recessed Dark Terminal Well
cavity = add_beveled_box("Cavity", (2.86, 2.86, 0.14), (0, 0, 0.37), bevel_w=0.40, bevel_seg=8, mat=mat_cavity)

# 4. Top-left 3 subtle metallic status pins (terminal titlebar echo, geometric & crisp)
for idx, (px, pmat) in enumerate([(-0.92, mat_amber), (-0.64, mat_rim), (-0.36, mat_rim)]):
    bpy.ops.mesh.primitive_cylinder_add(vertices=32, radius=0.075, depth=0.12, location=(px, 1.02, 0.45))
    pin = bpy.context.active_object
    pin.name = f"Pin_{idx}"
    bpy.ops.object.shade_smooth()
    pin.data.materials.append(pmat)

# 5. Subtle horizontal precision divider groove
add_beveled_box("HeaderDivider", (2.15, 0.04, 0.05), (0.0, 0.72, 0.44), bevel_w=0.012, bevel_seg=3, mat=mat_rim)

# 6. Sculpted 3D Glowing Amber Terminal Chevron ">" (two interlocking chamfered bars)
add_beveled_box(
    "ChevronTop",
    (1.06, 0.28, 0.24),
    (-0.46, 0.06, 0.54),
    rot=(0, 0, math.radians(-35)),
    bevel_w=0.055,
    bevel_seg=5,
    mat=mat_amber,
)
add_beveled_box(
    "ChevronBot",
    (1.06, 0.28, 0.24),
    (-0.46, -0.46, 0.54),
    rot=(0, 0, math.radians(35)),
    bevel_w=0.055,
    bevel_seg=5,
    mat=mat_amber,
)

# 7. Command Cursor / Pipeline Block "_" in machined amber-brass
add_beveled_box(
    "CursorBar",
    (0.86, 0.24, 0.22),
    (0.60, -0.58, 0.53),
    bevel_w=0.05,
    bevel_seg=5,
    mat=mat_amber_metal,
)

# 8. Secondary subtle command-set stack bars (representing saved command sets)
add_beveled_box("StackBar1", (0.76, 0.13, 0.14), (0.56, 0.18, 0.49), bevel_w=0.03, bevel_seg=4, mat=mat_rim)
add_beveled_box("StackBar2", (0.52, 0.13, 0.14), (0.44, -0.08, 0.49), bevel_w=0.03, bevel_seg=4, mat=mat_rim)

# Group tilt slightly for hero 3D depth
root_empty = bpy.data.objects.new("IconRoot", None)
scene.collection.objects.link(root_empty)
for obj in list(scene.collection.objects):
    if obj != root_empty and obj.type == "MESH":
        obj.parent = root_empty
root_empty.rotation_euler = (math.radians(14), math.radians(-10), math.radians(4))

# Studio 3-point lighting
def add_area_light(name, loc, rot_deg, energy, size, color):
    ldata = bpy.data.lights.new(name=name, type="AREA")
    ldata.energy = energy
    ldata.size = size
    ldata.color = color
    lobj = bpy.data.objects.new(name=name, object_data=ldata)
    scene.collection.objects.link(lobj)
    lobj.location = loc
    lobj.rotation_euler = tuple(math.radians(a) for a in rot_deg)
    return lobj


add_area_light("KeyLight", (4.2, 3.6, 5.8), (-28, 34, 0), energy=650, size=3.5, color=(1.0, 0.96, 0.90))
add_area_light("RimLight", (-4.8, 3.2, 4.0), (-25, -48, 0), energy=480, size=3.0, color=(0.72, 0.86, 1.0))
add_area_light("WarmFill", (0.5, -4.5, 3.2), (48, 0, 0), energy=260, size=4.0, color=(1.0, 0.72, 0.35))

# World subtle dark metallic environment reflection
world = bpy.data.worlds.new("StudioWorld")
scene.world = world
world.use_nodes = True
bg = world.node_tree.nodes.get("Background")
bg.inputs["Color"].default_value = (0.03, 0.04, 0.06, 1.0)
bg.inputs["Strength"].default_value = 0.65

# Camera
cam_data = bpy.data.cameras.new("Camera")
cam_data.lens = 58
cam_obj = bpy.data.objects.new("Camera", cam_data)
scene.collection.objects.link(cam_obj)
cam_obj.location = (0.0, -0.55, 7.3)
cam_obj.rotation_euler = (math.radians(4.5), 0.0, 0.0)
scene.camera = cam_obj

os.makedirs(os.path.dirname(os.path.abspath(out_path)), exist_ok=True)
scene.render.filepath = os.path.abspath(out_path)
bpy.ops.render.render(write_still=True)
print(f"Rendered krnr 3D icon -> {out_path}")
