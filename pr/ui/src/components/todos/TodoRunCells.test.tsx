import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { ContextDial, RunEffort, RunModel, modelOwner } from './TodoRunCells';

describe('modelOwner', () => {
  it.each([
    ['claude-opus-5-6', 'anthropic', 'anthropic'],
    ['anthropic/claude-opus-5.6', 'openrouter', 'anthropic'],
    ['openrouter/anthropic/claude-opus-5.6', 'openrouter', 'anthropic'],
    ['claude-opus-5-6', 'openrouter', 'anthropic'],
    ['openrouter/openai/gpt-5.5', undefined, 'openai'],
    ['openrouter/google/gemini-3-pro', 'openrouter', 'google'],
    ['gemini-3-pro', 'googleai', 'google'],
    ['mistralai/codestral', 'openrouter', 'mistral'],
    ['meta-llama/llama-4', 'openrouter', 'meta'],
    ['qwen/qwen3-coder', 'openrouter', 'qwen'],
    ['house-model', 'openrouter', undefined],
    [undefined, 'anthropic', 'anthropic'],
  ])('says who made %s served by %s', (model, provider, owner) => {
    expect(modelOwner(model, provider)).toBe(owner);
  });
});

describe('run cells', () => {
  it('shows the owner of a model served through OpenRouter, and how it was served', () => {
    const { container } = render(<RunModel model="openrouter/anthropic/claude-opus-5.6" provider="openrouter" />);
    expect(screen.getByRole('img', { name: 'Anthropic' })).toBeTruthy();
    expect(container.textContent).toBe('claude-opus-5.6via OpenRouter');
  });

  it('names an effort it has no scale for', () => {
    const { container } = render(<RunEffort effort="turbo" />);
    expect(container.textContent).toBe('turbo');
  });

  it('reads out how full the context is, and says when that is unknown', () => {
    const { rerender } = render(<ContextDial tokens={98_000} window={200_000} />);
    expect(screen.getByRole('img', { name: '49% of context used: 98,000 of 200,000 tokens' }).textContent).toBe('49');
    rerender(<ContextDial tokens={0} window={0} />);
    expect(screen.getByRole('img', { name: 'Context use not reported' }).textContent).toBe('–');
  });
});
