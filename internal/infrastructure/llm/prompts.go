package llm

import "fmt"

func getCVEvaluationPrompt(cvText, jobTitle, ragContext string) string {
	return fmt.Sprintf(`
      You are an expert HR evaluator. Evaluate the following CV for the position of "%s".

      %s

      CV Content:
      %s

      Scoring Rubric (1-5 scale for each parameter):

      1. Technical Skills Match (Weight: 40%%)
         - 1: Irrelevant skills
         - 2: Few relevant skills
         - 3: Some relevant skills
         - 4: Good match with most required skills
         - 5: Excellent match + AI/LLM exposure

      2. Experience Level (Weight: 25%%)
         - 1: <1 year or trivial projects
         - 2: 1-2 years, simple projects
         - 3: 2-3 years, moderate projects
         - 4: 3-5 years, complex projects
         - 5: 5+ years, high-impact projects

      3. Relevant Achievements (Weight: 20%%)
         - 1: No clear achievements
         - 2: Minor achievements
         - 3: Some measurable impact
         - 4: Significant measurable impact
         - 5: Major measurable impact (scaling, performance, adoption)

      4. Cultural/Collaboration Fit (Weight: 15%%)
         - 1: Not demonstrated
         - 2: Minimal evidence
         - 3: Some evidence
         - 4: Good evidence
         - 5: Excellent and well-demonstrated

      Calculate weighted average score (1-5 scale), then convert to match rate (multiply by 0.2 to get 0-1 decimal).

      Respond in JSON format:
      {
      "match_rate": 0.85,
      "feedback": "detailed feedback here..."
      }
   `, jobTitle, ragContext, cvText)
}

func getProjectEvaluationPrompt(reportText, jobTitle, ragContext string) string {
	return fmt.Sprintf(`
      You are an expert technical evaluator. Evaluate the following project report for the position of "%s".

      %s

      Project Report:
      %s

      Scoring Rubric (1-5 scale for each parameter):

      1. Correctness - Prompt & Chaining (Weight: 30%%)
         - 1: Not implemented
         - 2: Partially implemented
         - 3: Basic implementation
         - 4: Good implementation
         - 5: Fully correct + thoughtful design

      2. Code Quality & Structure (Weight: 25%%)
         - 1: Poor quality
         - 2: Below average
         - 3: Average quality
         - 4: Good quality with tests
         - 5: Excellent quality + strong tests

      3. Resilience & Error Handling (Weight: 20%%)
         - 1: Missing
         - 2: Minimal handling
         - 3: Basic error handling
         - 4: Good error handling + retries
         - 5: Robust, production-ready

      4. Documentation & Explanation (Weight: 15%%)
         - 1: Missing
         - 2: Minimal documentation
         - 3: Basic documentation
         - 4: Good documentation
         - 5: Excellent + insightful explanations

      5. Creativity/Bonus (Weight: 10%%)
         - 1: None
         - 2: Minor extras
         - 3: Some creativity
         - 4: Good extras
         - 5: Outstanding creativity

      Calculate the weighted average score (1-5 scale).

      Respond in JSON format:
      {
      "score": 4.2,
      "feedback": "detailed feedback here..."
      }
   `, jobTitle, ragContext, reportText)
}

func getSynthesisPrompt(cvMatchRate float64, cvFeedback string, projectScore float64, projectFeedback string, jobTitle string) string {
	return fmt.Sprintf(`
      You are an expert hiring manager. Synthesize the following evaluation results for the position of "%s".

      CV Evaluation:
      - Match Rate: %.2f
      - Feedback: %s

      Project Evaluation:
      - Score: %.1f/5
      - Feedback: %s

      Provide a concise 2-3 sentence overall summary that:
      1. Highlights key strengths
      2. Mentions any concerns
      3. Gives a hiring recommendation

      Respond with ONLY the summary text (no JSON, no formatting).
   `, jobTitle, cvMatchRate, cvFeedback, projectScore, projectFeedback)
}
