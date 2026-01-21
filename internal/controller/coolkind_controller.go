/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"fmt"
	"math"
	"strconv"

	"github.com/go-logr/logr"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	coolkindv1alpha1 "tutorial.kubebuilder.io/project/api/v1alpha1"
)

// CoolKindReconciler reconciles a CoolKind object
type CoolKindReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=coolkind.tutorial.kubebuilder.io,resources=coolkinds,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=coolkind.tutorial.kubebuilder.io,resources=coolkinds/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=coolkind.tutorial.kubebuilder.io,resources=coolkinds/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// This implementation creates geometric patterns of CoolKind resources with owner references.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.22.1/pkg/reconcile
func (r *CoolKindReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	// Fetch the CoolKind instance
	var coolKind coolkindv1alpha1.CoolKind
	if err := r.Get(ctx, req.NamespacedName, &coolKind); err != nil {
		if errors.IsNotFound(err) {
			log.Info("CoolKind resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
		log.Error(err, "Failed to get CoolKind")
		return ctrl.Result{}, err
	}

	log.Info("Reconciling CoolKind",
		"name", coolKind.Name,
		"namespace", coolKind.Namespace,
		"level", coolKind.Spec.Level,
		"pattern", coolKind.Spec.Pattern)

	// Check if we've reached the maximum depth
	if coolKind.Spec.Level >= 10 {
		log.Info("Maximum tree depth reached", "level", coolKind.Spec.Level)
		return ctrl.Result{}, nil
	}

	// Set default pattern if not specified
	pattern := coolKind.Spec.Pattern
	if pattern == "" {
		pattern = coolkindv1alpha1.LinearPattern
	}

	// Handle ManyToMany pattern specially
	if pattern == coolkindv1alpha1.ManyToManyPattern {
		if err := r.reconcileManyToMany(ctx, &coolKind, log); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil
	}

	// Create children based on the geometric pattern
	children, err := r.generateChildren(&coolKind, pattern)
	if err != nil {
		log.Error(err, "Failed to generate children")
		return ctrl.Result{}, err
	}

	// Create each child if it doesn't exist
	for _, child := range children {
		if err := r.createChildIfNotExists(ctx, &coolKind, child, log); err != nil {
			return ctrl.Result{}, err
		}
	}

	return ctrl.Result{}, nil
}

// generateChildren creates child specifications based on the geometric pattern
func (r *CoolKindReconciler) generateChildren(parent *coolkindv1alpha1.CoolKind, pattern coolkindv1alpha1.GeometricPattern) ([]*coolkindv1alpha1.CoolKind, error) {
	switch pattern {
	case coolkindv1alpha1.BinaryPattern:
		return r.generateBinaryChildren(parent), nil
	case coolkindv1alpha1.FibonacciPattern:
		return r.generateFibonacciChildren(parent), nil
	case coolkindv1alpha1.FractalPattern:
		return r.generateFractalChildren(parent), nil
	case coolkindv1alpha1.SpiralPattern:
		return r.generateSpiralChildren(parent), nil
	case coolkindv1alpha1.ManyToManyPattern:
		// ManyToMany is handled specially in Reconcile, return empty here
		return nil, nil
	default: // LinearPattern
		return r.generateLinearChildren(parent), nil
	}
}

// generateLinearChildren creates a single child (original behavior)
func (r *CoolKindReconciler) generateLinearChildren(parent *coolkindv1alpha1.CoolKind) []*coolkindv1alpha1.CoolKind {
	childName := fmt.Sprintf("%s-linear-%d", parent.Name, parent.Spec.Level+1)

	return []*coolkindv1alpha1.CoolKind{{
		ObjectMeta: metav1.ObjectMeta{
			Name:      childName,
			Namespace: parent.Namespace,
		},
		Spec: coolkindv1alpha1.CoolKindSpec{
			Level:   parent.Spec.Level + 1,
			Pattern: parent.Spec.Pattern,
			Foo:     &childName,
		},
	}}
}

// generateBinaryChildren creates 2 children (binary tree)
func (r *CoolKindReconciler) generateBinaryChildren(parent *coolkindv1alpha1.CoolKind) []*coolkindv1alpha1.CoolKind {
	children := make([]*coolkindv1alpha1.CoolKind, 2)

	for i := 0; i < 2; i++ {
		childName := fmt.Sprintf("%s-binary-%d-%s", parent.Name, parent.Spec.Level+1, []string{"left", "right"}[i])
		angle := strconv.FormatFloat(float64(i)*45.0, 'f', 2, 64) // 0° and 45° angles

		children[i] = &coolkindv1alpha1.CoolKind{
			ObjectMeta: metav1.ObjectMeta{
				Name:      childName,
				Namespace: parent.Namespace,
			},
			Spec: coolkindv1alpha1.CoolKindSpec{
				Level:   parent.Spec.Level + 1,
				Pattern: parent.Spec.Pattern,
				Angle:   &angle,
				Foo:     &childName,
			},
		}
	}

	return children
}

// generateFibonacciChildren creates children following fibonacci sequence
func (r *CoolKindReconciler) generateFibonacciChildren(parent *coolkindv1alpha1.CoolKind) []*coolkindv1alpha1.CoolKind {
	// Fibonacci sequence: 1, 1, 2, 3, 5, 8, 13...
	fibCount := r.fibonacci(parent.Spec.Level + 1)
	if fibCount > 5 { // Cap at 5 children to avoid explosion
		fibCount = 5
	}

	children := make([]*coolkindv1alpha1.CoolKind, fibCount)
	goldenAngle := 137.5 // Golden angle in degrees

	for i := 0; i < fibCount; i++ {
		childName := fmt.Sprintf("%s-fib-%d-%d", parent.Name, parent.Spec.Level+1, i)
		angleFloat := float64(i) * goldenAngle
		angle := strconv.FormatFloat(angleFloat, 'f', 2, 64)

		// Calculate spiral position
		radius := float64(i + 1)
		xFloat := radius * math.Cos(angleFloat*math.Pi/180)
		yFloat := radius * math.Sin(angleFloat*math.Pi/180)
		x := strconv.FormatFloat(xFloat, 'f', 6, 64)
		y := strconv.FormatFloat(yFloat, 'f', 6, 64)

		children[i] = &coolkindv1alpha1.CoolKind{
			ObjectMeta: metav1.ObjectMeta{
				Name:      childName,
				Namespace: parent.Namespace,
			},
			Spec: coolkindv1alpha1.CoolKindSpec{
				Level:    parent.Spec.Level + 1,
				Pattern:  parent.Spec.Pattern,
				Angle:    &angle,
				Position: &coolkindv1alpha1.Position{X: x, Y: y},
				Foo:      &childName,
			},
		}
	}

	return children
}

// generateFractalChildren creates children with configurable branching factor
func (r *CoolKindReconciler) generateFractalChildren(parent *coolkindv1alpha1.CoolKind) []*coolkindv1alpha1.CoolKind {
	branchingFactor := parent.Spec.BranchingFactor
	if branchingFactor == 0 {
		branchingFactor = 3 // Default to 3 branches
	}

	children := make([]*coolkindv1alpha1.CoolKind, branchingFactor)
	angleStep := 360.0 / float64(branchingFactor)

	for i := 0; i < branchingFactor; i++ {
		childName := fmt.Sprintf("%s-fractal-%d-%d", parent.Name, parent.Spec.Level+1, i)
		angleFloat := float64(i) * angleStep
		angle := strconv.FormatFloat(angleFloat, 'f', 2, 64)

		// Calculate position in a circle
		radius := 2.0 + float64(parent.Spec.Level)
		xFloat := radius * math.Cos(angleFloat*math.Pi/180)
		yFloat := radius * math.Sin(angleFloat*math.Pi/180)
		x := strconv.FormatFloat(xFloat, 'f', 6, 64)
		y := strconv.FormatFloat(yFloat, 'f', 6, 64)

		children[i] = &coolkindv1alpha1.CoolKind{
			ObjectMeta: metav1.ObjectMeta{
				Name:      childName,
				Namespace: parent.Namespace,
			},
			Spec: coolkindv1alpha1.CoolKindSpec{
				Level:           parent.Spec.Level + 1,
				Pattern:         parent.Spec.Pattern,
				BranchingFactor: branchingFactor,
				Angle:           &angle,
				Position:        &coolkindv1alpha1.Position{X: x, Y: y},
				Foo:             &childName,
			},
		}
	}

	return children
}

// generateSpiralChildren creates children in a spiral pattern
func (r *CoolKindReconciler) generateSpiralChildren(parent *coolkindv1alpha1.CoolKind) []*coolkindv1alpha1.CoolKind {
	// Create 2-3 children in spiral formation
	childCount := 2 + (parent.Spec.Level % 2) // Alternates between 2 and 3
	children := make([]*coolkindv1alpha1.CoolKind, childCount)

	for i := 0; i < childCount; i++ {
		childName := fmt.Sprintf("%s-spiral-%d-%d", parent.Name, parent.Spec.Level+1, i)

		// Archimedean spiral: r = a + b*θ
		thetaFloat := float64(i) * 120.0 // 120° apart
		theta := strconv.FormatFloat(thetaFloat, 'f', 2, 64)
		radius := 1.0 + float64(parent.Spec.Level)*0.5 + float64(i)*0.3

		xFloat := radius * math.Cos(thetaFloat*math.Pi/180)
		yFloat := radius * math.Sin(thetaFloat*math.Pi/180)
		x := strconv.FormatFloat(xFloat, 'f', 6, 64)
		y := strconv.FormatFloat(yFloat, 'f', 6, 64)

		children[i] = &coolkindv1alpha1.CoolKind{
			ObjectMeta: metav1.ObjectMeta{
				Name:      childName,
				Namespace: parent.Namespace,
			},
			Spec: coolkindv1alpha1.CoolKindSpec{
				Level:    parent.Spec.Level + 1,
				Pattern:  parent.Spec.Pattern,
				Angle:    &theta,
				Position: &coolkindv1alpha1.Position{X: x, Y: y},
				Foo:      &childName,
			},
		}
	}

	return children
}

// fibonacci calculates the nth fibonacci number
func (r *CoolKindReconciler) fibonacci(n int) int {
	if n <= 1 {
		return 1
	}
	a, b := 1, 1
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}
	return b
}

// createChildIfNotExists creates a child CoolKind if it doesn't already exist
func (r *CoolKindReconciler) createChildIfNotExists(ctx context.Context, parent *coolkindv1alpha1.CoolKind, child *coolkindv1alpha1.CoolKind, log logr.Logger) error {
	// Check if child already exists
	var existingChild coolkindv1alpha1.CoolKind
	childKey := types.NamespacedName{
		Name:      child.Name,
		Namespace: child.Namespace,
	}

	err := r.Get(ctx, childKey, &existingChild)
	if err != nil && !errors.IsNotFound(err) {
		log.Error(err, "Failed to get child CoolKind", "childName", child.Name)
		return err
	}

	if errors.IsNotFound(err) {
		// Set the owner reference to create the parent-child relationship
		if err := controllerutil.SetControllerReference(parent, child, r.Scheme); err != nil {
			log.Error(err, "Failed to set controller reference", "childName", child.Name)
			return err
		}

		log.Info("Creating child CoolKind",
			"childName", child.Name,
			"childLevel", child.Spec.Level,
			"pattern", child.Spec.Pattern,
			"position", child.Spec.Position,
			"angle", child.Spec.Angle)

		if err := r.Create(ctx, child); err != nil {
			log.Error(err, "Failed to create child CoolKind", "childName", child.Name)
			return err
		}

		log.Info("Successfully created child CoolKind", "childName", child.Name)
	} else {
		log.Info("Child CoolKind already exists", "childName", child.Name)
	}

	return nil
}

// reconcileManyToMany handles the special many-to-many pattern:
// - Root owns 10 children
// - 10 grandparents are created
// - Each child has owner refs to ALL grandparents (many-to-many)
func (r *CoolKindReconciler) reconcileManyToMany(ctx context.Context, root *coolkindv1alpha1.CoolKind, log logr.Logger) error {
	const count = 10

	// Only the root (level 0) triggers the many-to-many creation
	if root.Spec.Level != 0 {
		return nil
	}

	// Step 1: Create 10 grandparents (no owner refs, they are top-level)
	grandparents := make([]*coolkindv1alpha1.CoolKind, count)
	for i := 0; i < count; i++ {
		gpName := fmt.Sprintf("%s-grandparent-%d", root.Name, i)
		grandparents[i] = &coolkindv1alpha1.CoolKind{
			ObjectMeta: metav1.ObjectMeta{
				Name:      gpName,
				Namespace: root.Namespace,
			},
			Spec: coolkindv1alpha1.CoolKindSpec{
				Level:   2, // Grandparents are at level 2 (conceptually above children)
				Pattern: coolkindv1alpha1.ManyToManyPattern,
				Foo:     &gpName,
			},
		}
		if err := r.createIfNotExists(ctx, grandparents[i], log); err != nil {
			return err
		}
	}

	// Step 2: Fetch the created grandparents to get their UIDs for owner refs
	grandparentRefs := make([]metav1.OwnerReference, count)
	for i := 0; i < count; i++ {
		var gp coolkindv1alpha1.CoolKind
		if err := r.Get(ctx, types.NamespacedName{Name: grandparents[i].Name, Namespace: root.Namespace}, &gp); err != nil {
			log.Error(err, "Failed to get grandparent", "name", grandparents[i].Name)
			return err
		}
		grandparentRefs[i] = metav1.OwnerReference{
			APIVersion: gp.APIVersion,
			Kind:       gp.Kind,
			Name:       gp.Name,
			UID:        gp.UID,
		}
		// Ensure APIVersion and Kind are set
		if grandparentRefs[i].APIVersion == "" {
			grandparentRefs[i].APIVersion = "coolkind.tutorial.kubebuilder.io/v1alpha1"
		}
		if grandparentRefs[i].Kind == "" {
			grandparentRefs[i].Kind = "CoolKind"
		}
	}

	// Step 3: Create 10 children owned by root AND all grandparents (many-to-many)
	for i := 0; i < count; i++ {
		childName := fmt.Sprintf("%s-child-%d", root.Name, i)
		child := &coolkindv1alpha1.CoolKind{
			ObjectMeta: metav1.ObjectMeta{
				Name:      childName,
				Namespace: root.Namespace,
			},
			Spec: coolkindv1alpha1.CoolKindSpec{
				Level:   1, // Children are at level 1
				Pattern: coolkindv1alpha1.ManyToManyPattern,
				Foo:     &childName,
			},
		}

		// Set root as controller owner
		if err := controllerutil.SetControllerReference(root, child, r.Scheme); err != nil {
			log.Error(err, "Failed to set controller reference for child", "childName", childName)
			return err
		}

		// Add all grandparents as additional (non-controller) owners
		child.OwnerReferences = append(child.OwnerReferences, grandparentRefs...)

		if err := r.createIfNotExists(ctx, child, log); err != nil {
			return err
		}
	}

	log.Info("ManyToMany pattern complete",
		"root", root.Name,
		"grandparents", count,
		"children", count,
		"ownerRefsPerChild", count+1) // +1 for root

	return nil
}

// createIfNotExists creates a CoolKind if it doesn't already exist (without owner ref setup)
func (r *CoolKindReconciler) createIfNotExists(ctx context.Context, obj *coolkindv1alpha1.CoolKind, log logr.Logger) error {
	var existing coolkindv1alpha1.CoolKind
	err := r.Get(ctx, types.NamespacedName{Name: obj.Name, Namespace: obj.Namespace}, &existing)
	if err != nil && !errors.IsNotFound(err) {
		log.Error(err, "Failed to get CoolKind", "name", obj.Name)
		return err
	}

	if errors.IsNotFound(err) {
		log.Info("Creating CoolKind", "name", obj.Name, "level", obj.Spec.Level, "ownerRefs", len(obj.OwnerReferences))
		if err := r.Create(ctx, obj); err != nil {
			log.Error(err, "Failed to create CoolKind", "name", obj.Name)
			return err
		}
		log.Info("Successfully created CoolKind", "name", obj.Name)
	} else {
		log.Info("CoolKind already exists", "name", obj.Name)
	}

	return nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *CoolKindReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&coolkindv1alpha1.CoolKind{}).
		Named("coolkind").
		Complete(r)
}
