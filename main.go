package main

import (
	"fmt"
	"log"
)

var (
	KnapsackItems = []Item{
		{Weight: 20, Value: 6},
		{Weight: 30, Value: 5},
		{Weight: 60, Value: 8},
		{Weight: 90, Value: 7},
		{Weight: 50, Value: 6},
		{Weight: 70, Value: 9},
		{Weight: 30, Value: 4},
	}
	KnapsackCapacity = 120
)

type Individual struct {
	Chromosome []int
	Fitness    float64
}

type Population []*Individual

func (p Population) Len() int {
	return len(p)
}

func (p Population) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]
}

func (p Population) Less(i, j int) bool {
	return p[i].Fitness < p[j].Fitness
}

// GeneticAlgorithmInterface defines the interface for a generic genetic algorithm
type GeneticAlgorithmInterface interface {
	// Selection selects an individual from the population for reproduction
	Selection(population Population) *Individual

	// Crossover combines genetic information from two parent individuals
	Crossover(parent1, parent2 *Individual) (*Individual, *Individual)

	// Mutation introduces random changes into individuals' genetic material
	Mutation(individual *Individual) *Individual

	// Fitness function evaluates how good a solution is
	Fitness(individual *Individual) float64

	// Parameters that should be available
	GetNumberOfTrials() int
	GetPopulationSize() int
	GetCrossoverProbability() float64
	GetMutationProbability() float64
	GetBestIndividual() *Individual

	// Run the genetic algorithm
	Run() Population
}

func main() {
	items := KnapsackItems
	capacity := KnapsackCapacity

	knapsackGA, err := NewKnapsackGA(100, 10000, 0.01, 0.9, items, capacity, 0.01)
	if err != nil {
		log.Fatalf("Error creating KnapsackGA: %v", err)
	}

	knapsackGA.Run()
	bestIndividual := knapsackGA.GetBestIndividual()

	fmt.Printf("Best individual: %v\n", bestIndividual.Chromosome)
	fmt.Printf("Best fitness: %f\n", bestIndividual.Fitness)

	dpSolution := knapsackGA.DynamicProgrammingSolution()
	fmt.Printf("DP solution: %v\n", dpSolution.Chromosome)
	fmt.Printf("DP fitness: %f\n", dpSolution.Fitness)
}
