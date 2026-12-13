"""Bound delivery attempts in one offline fixture batch."""


def drain(handoff, receive, budget):
    if type(budget) is not int or budget < 0:
        raise ValueError("delivery budget must be a nonnegative integer")
    if budget == 0:
        return
    for key in handoff.pending()[:budget]:
        handoff.deliver(key, receive)
