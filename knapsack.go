package main

import (
	"fmt"
	"math/rand"
	"sort"
)

type Knapsack struct {
	Capacity int
	Items    []int
}

type Item struct {
	Weight int
	Value  int
}

type KnapsackGA struct {
	numberOfTrials int
	populationSize int
	mutationRate   float64
	crossoverRate  float64
	items          []Item
	capacity       int
	penalty        float64
	bestIndividual *Individual
}

func NewKnapsackGA(numberOfTrials int, populationSize int, mutationRate float64, crossoverRate float64, items []Item, capacity int, penalty float64) (*KnapsackGA, error) {
	//  add error handling
	if numberOfTrials <= 0 {
		return nil, fmt.Errorf("number of trials must be greater than 0")
	}
	if populationSize <= 0 {
		return nil, fmt.Errorf("population size must be greater than 0")
	}
	if mutationRate <= 0 || mutationRate >= 1 || crossoverRate <= 0 || crossoverRate >= 1 {
		return nil, fmt.Errorf("mutation and crossover rates must be between 0 and 1")
	}
	if penalty <= 0 {
		return nil, fmt.Errorf("penalty must be greater than 0")
	}
	if len(items) == 0 || capacity <= 0 {
		return nil, fmt.Errorf("items and capacity must be non-empty and positive")
	}

	return &KnapsackGA{
		numberOfTrials: numberOfTrials,
		populationSize: populationSize,
		mutationRate:   mutationRate,
		crossoverRate:  crossoverRate,
		items:          items,
		capacity:       capacity,
		penalty:        penalty,
		bestIndividual: nil,
	}, nil
}

func (k *KnapsackGA) Selection(population Population) *Individual {
	totalFitness := 0.0
	for _, individual := range population {
		totalFitness += individual.Fitness
	}

	// generate a random number between 0 and totalFitness
	spin := rand.Float64() * totalFitness
	fitnessSum := 0.0
	for _, individual := range population {
		fitnessSum += individual.Fitness
		if spin <= fitnessSum {
			// make a copy of the individual
			newIndividual := &Individual{
				Chromosome: make([]int, len(individual.Chromosome)),
				Fitness:    individual.Fitness,
			}
			copy(newIndividual.Chromosome, individual.Chromosome)
			return newIndividual
		}
	}
	return nil
}

func (k *KnapsackGA) Crossover(parent1, parent2 *Individual) (*Individual, *Individual) {
	child1 := &Individual{
		Chromosome: make([]int, len(parent1.Chromosome)),
		Fitness:    0,
	}
	child2 := &Individual{
		Chromosome: make([]int, len(parent2.Chromosome)),
		Fitness:    0,
	}
	// generate a random number between 0 and 1
	spin := rand.Float64()
	if spin <= k.crossoverRate {
		crossPoint := rand.Intn(len(parent1.Chromosome))
		copy(child1.Chromosome, parent1.Chromosome[:crossPoint])
		copy(child2.Chromosome, parent2.Chromosome[:crossPoint])

		copy(child1.Chromosome[crossPoint:], parent2.Chromosome[crossPoint:])
		copy(child2.Chromosome[crossPoint:], parent1.Chromosome[crossPoint:])
	} else {
		copy(child1.Chromosome, parent1.Chromosome)
		copy(child2.Chromosome, parent2.Chromosome)
	}

	// calculate fitness
	child1.Fitness = k.Fitness(child1)
	child2.Fitness = k.Fitness(child2)

	return child1, child2
}

func (k *KnapsackGA) Mutation(individual *Individual) *Individual {
	mutatedIndividual := &Individual{
		Chromosome: make([]int, len(individual.Chromosome)),
		Fitness:    0,
	}

	copy(mutatedIndividual.Chromosome, individual.Chromosome)

	// generate a random number between 0 and 1
	randomNumber := rand.Float64()
	if randomNumber < k.mutationRate {
		mutationPoint := rand.Intn(len(mutatedIndividual.Chromosome))
		mutatedIndividual.Chromosome[mutationPoint] = 1 - mutatedIndividual.Chromosome[mutationPoint]
	}

	mutatedIndividual.Fitness = k.Fitness(mutatedIndividual)

	return mutatedIndividual
}

func (k *KnapsackGA) Fitness(individual *Individual) float64 {
	// fitness is not set (or zero), calculate it
	fitness := 0.0
	weight := 0
	if individual.Fitness == 0 {
		for i, item := range individual.Chromosome {
			if item == 1 {
				fitness += float64(k.items[i].Value)
				weight += k.items[i].Weight
			}
		}
		if weight > k.capacity {
			// handle weight too high
			fitness = k.penalty // set to penalty for now
		}
	}
	individual.Fitness = fitness
	return fitness
}

func (k *KnapsackGA) GetNumberOfTrials() int {
	return k.numberOfTrials
}

func (k *KnapsackGA) GetPopulationSize() int {
	return k.populationSize
}

func (k *KnapsackGA) GetCrossoverProbability() float64 {
	return k.crossoverRate
}

func (k *KnapsackGA) GetMutationProbability() float64 {
	return k.mutationRate
}

func (k *KnapsackGA) GetBestIndividual() *Individual {
	return k.bestIndividual
}

func (k *KnapsackGA) Run() Population {
	// create initial population
	initialPopulation := make(Population, k.populationSize)

	for i := range initialPopulation {
		newIndividual := &Individual{
			Chromosome: make([]int, len(k.items)),
			Fitness:    0.0,
		}
		for j := range newIndividual.Chromosome {
			newIndividual.Chromosome[j] = rand.Intn(2)
		}
		newIndividual.Fitness = k.Fitness(newIndividual)
		initialPopulation[i] = newIndividual
	}

	// run the genetic algorithm for N trials
	for i := 0; i < k.numberOfTrials; i++ {
		newPopulation := make(Population, 0, k.populationSize)
		for j := 0; j < k.populationSize/2; j++ {
			// selection
			selectedIndividualOne := k.Selection(initialPopulation)
			selectedIndividualTwo := k.Selection(initialPopulation)

			// crossover
			childOne, childTwo := k.Crossover(selectedIndividualOne, selectedIndividualTwo)

			// mutation
			mutatedChildOne := k.Mutation(childOne)
			mutatedChildTwo := k.Mutation(childTwo)

			// add to the new Population
			newPopulation = append(newPopulation, mutatedChildOne, mutatedChildTwo)
		}

		// sort the new population by fitness
		sort.Sort(newPopulation)

		// set the best individual
		k.bestIndividual = newPopulation[len(newPopulation)-1]

		// update the initial population
		initialPopulation = newPopulation
	}

	return initialPopulation
}

func (k *KnapsackGA) DynamicProgrammingSolution() *Individual {
	dp := make(map[int]map[int]int)
	chromosome := make([]int, len(k.items))
	best := k.Dfs(0, k.capacity, dp)
	chromosome = k.ReconstructSolution(dp, best)
	return &Individual{
		Chromosome: chromosome,
		Fitness:    float64(best),
	}
}

func (k *KnapsackGA) Dfs(start int, remainingWeight int, memo map[int]map[int]int) int {
	if start == len(k.items) {
		return 0
	}
	if remainingWeight < 0 {
		return -1
	}
	if memo[start] != nil && memo[start][remainingWeight] != 0 {
		return memo[start][remainingWeight]
	}

	ans := max(0, k.Dfs(start+1, remainingWeight, memo))
	if remainingWeight-k.items[start].Weight >= 0 {
		ans = max(ans, k.items[start].Value+k.Dfs(start+1, remainingWeight-k.items[start].Weight, memo))
	}
	if memo[start] == nil {
		memo[start] = make(map[int]int)
	}
	memo[start][remainingWeight] = ans
	return ans
}

func (k *KnapsackGA) ReconstructSolution(dp map[int]map[int]int, best int) []int {
	chromosome := make([]int, len(k.items))
	remainingWeight := k.capacity

	for i := 0; i < len(k.items); i++ {
		if dp[i+1] != nil && dp[i+1][remainingWeight] < dp[i][remainingWeight] {
			chromosome[i] = 1
			remainingWeight -= k.items[i].Weight
		} else {
			chromosome[i] = 0
		}
	}
	return chromosome
}
