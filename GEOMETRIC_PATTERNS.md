# CoolKind Geometric Patterns

This Kubernetes controller creates beautiful geometric patterns using CoolKind resources with owner references. Each pattern creates different tree structures that demonstrate various mathematical and geometric concepts.

## Available Patterns

### 1. Linear Pattern (Default)
- **Pattern**: `linear`
- **Behavior**: Creates a single child per node (simple chain)
- **Use Case**: Basic parent-child relationships
- **Example**: `root → child-1 → child-2 → child-3...`

### 2. Binary Tree Pattern
- **Pattern**: `binary`
- **Behavior**: Creates exactly 2 children per node (left and right)
- **Angles**: 0° and 45° for left and right branches
- **Use Case**: Classic binary tree structures
- **Growth**: Exponential (2^level nodes at each level)

### 3. Fibonacci Spiral Pattern
- **Pattern**: `fibonacci`
- **Behavior**: Creates children following the Fibonacci sequence (1, 1, 2, 3, 5...)
- **Positioning**: Uses golden angle (137.5°) for optimal spiral arrangement
- **Coordinates**: Calculated using polar coordinates with increasing radius
- **Use Case**: Natural growth patterns, sunflower seed arrangements
- **Cap**: Limited to 5 children per node to prevent resource explosion

### 4. Fractal Tree Pattern
- **Pattern**: `fractal`
- **Behavior**: Creates N children per node (configurable branching factor)
- **Configuration**: `branchingFactor` field (1-10, default: 3)
- **Positioning**: Children arranged in a circle around parent
- **Angles**: Evenly distributed (360° / branchingFactor)
- **Use Case**: Fractal trees, neural networks, organizational structures

### 5. Spiral Pattern
- **Pattern**: `spiral`
- **Behavior**: Creates 2-3 children in Archimedean spiral formation
- **Formula**: r = a + b*θ (where θ increases by 120° per child)
- **Variation**: Alternates between 2 and 3 children per level
- **Use Case**: Galaxy spirals, shell patterns, artistic arrangements

## Geometric Properties

### Coordinate System
Each child resource includes:
- **Position**: `{x, y}` coordinates in 2D space (stored as strings for CRD compatibility)
- **Angle**: Angular position in degrees (stored as string)
- **Level**: Depth in the tree structure (integer)

### Mathematical Formulas

#### Fibonacci Spiral
```
angle = i * 137.5° (golden angle)
radius = i + 1
x = radius * cos(angle)
y = radius * sin(angle)
```

#### Fractal Circle
```
angleStep = 360° / branchingFactor
angle = i * angleStep
radius = 2.0 + level
x = radius * cos(angle)
y = radius * sin(angle)
```

#### Archimedean Spiral
```
theta = i * 120°
radius = 1.0 + level*0.5 + i*0.3
x = radius * cos(theta)
y = radius * sin(theta)
```

## Usage Examples

### Binary Tree
```yaml
apiVersion: coolkind.tutorial.kubebuilder.io/v1alpha1
kind: CoolKind
metadata:
  name: binary-root
spec:
  level: 0
  pattern: binary
```

### Fractal Tree with 5 Branches
```yaml
apiVersion: coolkind.tutorial.kubebuilder.io/v1alpha1
kind: CoolKind
metadata:
  name: fractal-root
spec:
  level: 0
  pattern: fractal
  branchingFactor: 5
```

### Fibonacci Spiral
```yaml
apiVersion: coolkind.tutorial.kubebuilder.io/v1alpha1
kind: CoolKind
metadata:
  name: fibonacci-root
spec:
  level: 0
  pattern: fibonacci
```

## Resource Growth

| Pattern | Level 1 | Level 2 | Level 3 | Level 4 |
|---------|---------|---------|---------|---------|
| Linear | 1 | 1 | 1 | 1 |
| Binary | 2 | 4 | 8 | 16 |
| Fibonacci | 1 | 2 | 3 | 5 |
| Fractal (3) | 3 | 9 | 27 | 81 |
| Spiral | 2-3 | 4-9 | 8-27 | 16-81 |

## Safety Features

- **Depth Limit**: All patterns stop at level 10 to prevent infinite recursion
- **Resource Caps**: Fibonacci pattern capped at 5 children per node
- **Owner References**: Automatic garbage collection when parent is deleted
- **Idempotency**: Won't create duplicate children if they already exist

## Visualization

The geometric coordinates can be used to visualize the tree structures in 2D space, showing the mathematical beauty of each pattern. The owner reference relationships ensure proper Kubernetes resource management while maintaining the geometric integrity of each pattern.
